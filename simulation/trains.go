package simulation

import "sort"

type Path []string

type Move struct {
	TrainID int
	Station string
}

// INFO represents one moving entity
// INFO Pos is current index in Path
// INFO Wait counts how many turns a train was unable to move
type Train struct {
	ID   int
	Path Path
	Pos  int
	Done bool
	Wait int
}

// INFO check if train is allowed to move form a station to another(only validation)
// INFO in current turn based: station occup, head on collision preventation
func canMove(
	from string,
	to string,
	start string,
	end string,
	occupied map[string]int,
	edgeUsed map[string]bool,
	freeingStations map[string]bool,
	reserved map[string]bool,
) bool {

	// Check if the track/edge has already been used this turn
	// Otherwise test 4 runs all trains in 1 turn
	edge := from + "->" + to
	if edgeUsed[edge] {
		return false
	}

	// Check station occupancy (only for non-start/end stations)
	if to != end && to != start {
		if _, taken := occupied[to]; taken {
			// Only enter if current occupant is leaving
			if !freeingStations[to] {
				return false
			}
		}

		// Check if reserved by another train this turn
		if reserved[to] {
			return false
		}
	}

	// INFO check collision (no head-on swaps)
	reverse := to + "->" + from
	if edgeUsed[reverse] {
		return false
	}

	return true
}

// INFO scheduel moves trains along the required path (full simulation)
// INFO paths takes multible paths from pathfinder algorithm
func Schedule(paths []Path, trainCount int, start string, end string) [][]Move {
	if len(paths) == 0 || trainCount < 1 {
		return nil
	}

	// Distribute trains across paths optimally
	// Strategy: distribute proportionally to path length (shorter paths get more trains)
	distribution := distributeTrains(paths, trainCount)

	// Create trains based on distribution
	trains := make([]*Train, trainCount)
	trainIdx := 0
	for pathIdx, count := range distribution {
		for i := 0; i < count; i++ {
			trains[trainIdx] = &Train{
				ID:   trainIdx + 1,
				Path: paths[pathIdx],
				Pos:  0,
				Done: false,
				Wait: 0,
			}
			trainIdx++
		}
	}

	// Track which stations are occupied (except start/end)
	occupied := make(map[string]int)

	// All trains start at position 0 (start station)
	// Start station can hold infinite trains, so we don't track it in 'occupied'

	//INFO run in right order or turns
	//INFO every iteration is on simulöation turn
	var turns [][]Move

	// Run simulation turn by turn
	for {
		moved := false
		var moves []Move

		// Collision tracking per turn
		edgeUsed := make(map[string]bool)        // Tracks which edges are used this turn
		planned := make(map[int]string)          // Maps train ID to its next station
		freeingStations := make(map[string]bool) // Stations being vacated this turn
		reserved := make(map[string]bool)        // Stations reserved this turn

		// Planning phase: decide which trains can move
		// Priority: shortest remaining path first, then waiting trains
		order := make([]int, len(trains))
		for i := range trains {
			order[i] = i
		}

		// Sort by priority:
		// 1. Trains closest to finish (fewer remaining steps)
		// 2. Trains that have waited longer
		// 3. Train ID as tiebreaker
		sort.Slice(order, func(i, j int) bool {
			ti := trains[order[i]]
			tj := trains[order[j]]

			// Done trains go to the back
			if ti.Done && !tj.Done {
				return false
			}
			if !ti.Done && tj.Done {
				return true
			}
			if ti.Done && tj.Done {
				return ti.ID < tj.ID
			}

			// Calculate remaining steps
			remainingI := len(ti.Path) - ti.Pos - 1
			remainingJ := len(tj.Path) - tj.Pos - 1

			// Prioritize trains closer to completion
			if remainingI != remainingJ {
				return remainingI < remainingJ
			}

			// If equal distance, prioritize trains that waited longer
			if ti.Wait != tj.Wait {
				return ti.Wait > tj.Wait
			}

			// Tiebreaker: lower train ID
			return ti.ID < tj.ID
		})

		// Try to plan moves for each train
		for _, idx := range order {
			train := trains[idx]

			// Skip trains that are done or at the end of their path
			if train.Done || train.Pos+1 >= len(train.Path) {
				continue
			}

			from := train.Path[train.Pos]
			to := train.Path[train.Pos+1]

			// Check if this move is allowed
			if !canMove(from, to, start, end, occupied, edgeUsed, freeingStations, reserved) {
				train.Wait++ // Increment wait counter
				continue
			}

			// Reserve the move
			planned[train.ID] = to
			edgeUsed[from+"->"+to] = true

			// Mark current station as freeing up (if not start)
			if from != start {
				freeingStations[from] = true
			}

			// Reserve the destination (if not end or start)
			if to != end && to != start {
				reserved[to] = true
			}
		}

		// Execution phase: actually move the trains
		for _, idx := range order {
			train := trains[idx]

			nextStation, ok := planned[train.ID]
			if !ok {
				continue
			}

			currentStation := train.Path[train.Pos]

			// Release old station (if not start)
			if currentStation != start {
				delete(occupied, currentStation)
			}

			// Move train
			train.Pos++
			train.Wait = 0
			moved = true

			// Occupy new station (if not end)
			if nextStation != end {
				occupied[nextStation] = train.ID
			}

			// Record the move
			moves = append(moves, Move{
				TrainID: train.ID,
				Station: nextStation,
			})

			// Check if train reached destination
			if train.Pos == len(train.Path)-1 {
				train.Done = true
			}
		}

		// If no trains moved, we're stuck or done
		if !moved {
			break
		}

		turns = append(turns, moves)
	}

	return turns
}

// distributeTrains optimally assigns trains to paths
// Uses the greedy "minimum load" strategy from the working project
func distributeTrains(paths []Path, trainCount int) []int {
	if len(paths) == 0 {
		return nil
	}

	if len(paths) == 1 {
		return []int{trainCount}
	}

	// Track how many trains assigned to each path
	counts := make([]int, len(paths))

	// Path lengths (number of steps = length - 1)
	pathLengths := make([]int, len(paths))
	for i, path := range paths {
		pathLengths[i] = len(path) - 1
	}

	// For each train, assign to path with minimum (pathLength + currentCount)
	// This balances load naturally
	for t := 0; t < trainCount; t++ {
		bestPath := 0
		bestScore := pathLengths[0] + counts[0]

		for p := 1; p < len(paths); p++ {
			score := pathLengths[p] + counts[p]
			if score < bestScore {
				bestScore = score
				bestPath = p
			}
		}

		counts[bestPath]++
	}

	return counts
}

// SimulateTurns runs the simulation and returns the number of turns
func SimulateTurns(paths []Path, trainCount int, start, end string) int {
	turns := Schedule(paths, trainCount, start, end)
	return len(turns)
}
