package simulation

//INFO about the scheduler:
//INFO runs turn-by-turn
//INFO checks if station is occupied
//INFO prevend head on collision
//INFO ensure no starvation happening
//INFO priority is on shortest remaining paths

import "sort"

type Path []string

type Move struct {
	TrainID int
	Station string
}

// INFO represent one moving entity
// INFOPos is current index in Path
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

	//INFO occupacy
	if to != end && to != start {
		if _, taken := occupied[to]; taken {
			//INFO only enter ir current train leaves station
			if !freeingStations[to] {
				return false
			}
		}

		// INFO check if reserved by another train this turn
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

	// INFO create trains, to know how many trains to run
	trains := make([]*Train, trainCount)
	for i := 0; i < trainCount; i++ {
		path := paths[i%len(paths)]
		trains[i] = &Train{
			ID:   i + 1,
			Path: path,
			Pos:  0,
			Done: false,
			Wait: 0,
		}
	}

	//INFO check if station is occupied
	occupied := make(map[string]int)

	//INFO every train starts at possition 0
	for _, train := range trains {
		if train.Path[0] != start {
			occupied[train.Path[0]] = train.ID
		}
	}

	//INFO run in right order or turns
	//INFO every iteration is on simulöation turn
	var turns [][]Move

	for {
		moved := false
		var moves []Move

		//INFO collision traking per turn
		edgeUsed := make(map[string]bool)
		planned := make(map[int]string)
		freeingStations := make(map[string]bool)
		reserved := make(map[string]bool)

		//INFO planning phase (shortest-path priority + fairness)
		//INFO order: shortes remaining path first -> waiting trains gain priority
		order := make([]int, len(trains))
		for i := range trains {
			order[i] = i
		}

		//INFO closest train first then next
		sort.Slice(order, func(i, j int) bool {
			ti := trains[order[i]]
			tj := trains[order[j]]

			ri := len(ti.Path) - ti.Pos
			rj := len(tj.Path) - tj.Pos

			//INFO first use distance then time
			if ri != rj {
				return ri < rj
			}
			return ti.Wait > tj.Wait
		})

		for _, idx := range order {
			train := trains[idx]

			if train.Done || train.Pos+1 >= len(train.Path) {
				continue
			}

			from := train.Path[train.Pos]
			to := train.Path[train.Pos+1]

			//INFO pass map
			if !canMove(from, to, start, end, occupied, edgeUsed, freeingStations, reserved) {
				train.Wait++
				continue
			}

			//INFO reserve the move
			planned[train.ID] = to
			edgeUsed[from+"->"+to] = true

			//INFO mark a s free
			if from != start {
				freeingStations[from] = true
			}

			// INFO reserve the destination so no one else grabs it this turn
			if to != end && to != start {
				reserved[to] = true
			}
		}

		//INFO execution phase
		//INFO move only appoved moves
		//INFO more then one move per turn, if more trains
		for _, idx := range order {
			train := trains[idx]

			nextStation, ok := planned[train.ID]
			if !ok {
				continue
			}

			currentStation := train.Path[train.Pos]

			//INFO release old station
			if currentStation != start {
				delete(occupied, currentStation)
			}

			//INFO move train
			train.Pos++
			train.Wait = 0
			moved = true

			//INFO occupy new station
			if nextStation != end {
				occupied[nextStation] = train.ID
			}

			moves = append(moves, Move{
				TrainID: train.ID,
				Station: nextStation,
			})

			//INFO are we there yet?
			if train.Pos == len(train.Path)-1 {
				train.Done = true
			}
		}

		if !moved {
			break
		}

		turns = append(turns, moves)
	}

	return turns
}
