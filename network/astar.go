package network

import (
	"container/heap"
	"pathfinder/simulation"
	"sort"
)

type AStar struct {
	Trains       int
	UseHeuristic bool // Set to true to use A* with Manhattan, false for Dijkstra
}

func (a AStar) Name() string {
	return "A*"
}

// Main entry point - finds best paths using simulation
func (a AStar) FindPaths(net *Network, start, end string) []Path {

	candidates := a.findAllDisjointPaths(net, start, end)

	sort.Slice(candidates, func(i, j int) bool {
		return len(candidates[i]) < len(candidates[j])
	})

	//disjointPaths := a.filterDisjoint(candidates, start, end)

	//if a.Trains <= 0 || len(disjointPaths) == 0 {
	if a.Trains <= 0 || len(candidates) == 0 {
		//return disjointPaths
		return candidates
	}
	// Use simulation to find the optimal number of paths
	return a.bestPathsSimulation(candidates, start, end)
}

// Simulate to find the best number of paths to use
func (a AStar) bestPathsSimulation(paths []Path, start, end string) []Path {
	if len(paths) == 0 {
		return paths
	}

	// Sort paths by length (shortest first)
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	bestTurns := int(^uint(0) >> 1) // Max int
	bestK := 1

	// Try using 1, 2, 3... up to all paths
	for k := 1; k <= len(paths); k++ {
		subset := paths[:k]

		// Convert to simulation format
		simPaths := make([]simulation.Path, len(subset))
		for i, p := range subset {
			simPaths[i] = simulation.Path(p)
		}

		// Run simulation to see how many turns this takes
		turns := simulation.SimulateTurns(simPaths, a.Trains, start, end)

		// Keep track of best result
		if turns < bestTurns {
			bestTurns = turns
			bestK = k
		}
		// Don't break early - sometimes more paths can be better
	}

	return paths[:bestK]
}

// INFO find shortes path and mark nodes as used
func (a AStar) findAllDisjointPaths(net *Network, start, end string) []Path {
	var paths []Path
	//INFO keep track of used stations, not start and end
	unavaidable := make(map[string]bool)
	usedEdges := make(map[string]bool)

	for {
		//INFO fin d shortes path in current graph
		path := a.findShortestPath(net, start, end, usedEdges, unavaidable)
		usedEdges[start+"->"+end] = true
		if path == nil {
			//INFO not mor paths
			break
		}
		paths = append(paths, path)

		for i := 0; i < len(path)-1; i++ {
			from := path[i]
			to := path[i+1]
			edge := from + "->" + to
			usedEdges[edge] = true
		}

		//INFO mark station in thes path as unavaidable
		for _, station := range path {
			if station != start && station != end {
				unavaidable[station] = true
			}
		}
	}
	return paths
}

func (a AStar) filterDisjoint(paths []Path, start, end string) []Path {
	if len(paths) == 0 {
		return nil
	}

	// Extract internal nodes (not start or end) for each path
	internals := make([][]string, len(paths))
	edgeCounts := make([]int, len(paths))

	for i, path := range paths {
		edgeCounts[i] = len(path) - 1
		for _, station := range path {
			if station != start && station != end {
				internals[i] = append(internals[i], station)
			}
		}
	}

	// Best combination found so far
	var bestChosen []int
	bestSumEdges := -1

	// DFS to try all combinations
	var dfs func(i int, chosen []int, used map[string]bool, sumEdges int)
	dfs = func(i int, chosen []int, used map[string]bool, sumEdges int) {
		// Processed all paths
		if i == len(paths) {
			// Update best if this is better
			if len(chosen) > len(bestChosen) {
				bestChosen = make([]int, len(chosen))
				copy(bestChosen, chosen)
				bestSumEdges = sumEdges
			} else if len(chosen) == len(bestChosen) {
				// Same count, prefer lower total cost
				if bestSumEdges == -1 || sumEdges < bestSumEdges {
					bestChosen = make([]int, len(chosen))
					copy(bestChosen, chosen)
					bestSumEdges = sumEdges
				}
			}
			return
		}

		// Try not including path i
		dfs(i+1, chosen, used, sumEdges)

		// Try including path i if no conflicts
		canInclude := true
		for _, station := range internals[i] {
			if used[station] {
				canInclude = false
				break
			}
		}

		if canInclude {
			// Create new used map with this path's stations
			newUsed := make(map[string]bool, len(used)+len(internals[i]))
			for k, v := range used {
				newUsed[k] = v
			}
			for _, station := range internals[i] {
				newUsed[station] = true
			}

			newChosen := append(append([]int(nil), chosen...), i)
			newSum := sumEdges + edgeCounts[i]

			dfs(i+1, newChosen, newUsed, newSum)
		}
	}

	dfs(0, []int{}, map[string]bool{}, 0)

	// Build result from best chosen indices
	result := make([]Path, 0, len(bestChosen))
	for _, idx := range bestChosen {
		result = append(result, paths[idx])
	}

	return result
}

func (a AStar) findShortestPenaltyPath(net *Network, start, end string, nodeUsage map[string]int) Path {
	// 1. Initialize Priority Queue
	pq := &PriorityQueue{}
	heap.Init(pq)

	// Start with the starting station
	heap.Push(pq, &Item{Name: start, Priority: 0})

	// 2. Initialize Maps
	cameFrom := make(map[string]string)
	gScore := make(map[string]int)
	gScore[start] = 0
	visited := make(map[string]bool)

	// Constants
	const PENALTY_WEIGHT = 5000 // Huge cost to discourage re-use

	// 3. Main Loop
	for pq.Len() > 0 {
		current := heap.Pop(pq).(*Item).Name

		// Skip if processed
		if visited[current] {
			continue
		}
		visited[current] = true

		// Goal Check
		if current == end {
			return a.reconstructPath(cameFrom, start, end)
		}

		// Explore Neighbors
		for _, next := range net.Conns[current] {
			// Note: We do NOT check for 'unavailable' or 'usedEdges' here.
			// We allow overlaps, but make them expensive.

			if visited[next] {
				continue
			}

			// --- PENALTY LOGIC START ---
			// Base movement cost is 1
			moveCost := 1

			// Add massive penalty if this node has been used before
			if usageCount, ok := nodeUsage[next]; ok {
				moveCost += (usageCount * PENALTY_WEIGHT)
			}

			tentative := gScore[current] + moveCost
			// --- PENALTY LOGIC END ---

			// Check if this path is better
			oldScore, exists := gScore[next]
			if !exists || tentative < oldScore {
				gScore[next] = tentative
				cameFrom[next] = current

				// Calculate f-score (Priority)
				priority := tentative
				if a.UseHeuristic {
					h := manhattan(
						net.Stations[next].X, net.Stations[next].Y,
						net.Stations[end].X, net.Stations[end].Y,
					)
					priority += h
				}

				heap.Push(pq, &Item{Name: next, Priority: priority})
			}
		}
	}

	return nil // No path found
}

func (a AStar) findPathOptions(net *Network, start, end string) []Path {
	var candidates []Path

	// Track how many times a node has been used across ALL found paths
	nodeUsage := make(map[string]int)

	// We try to find many variations of paths
	// 100 is an arbitrary limit to build a good "pool" for the filter
	for i := 0; i < 100; i++ {
		// Pass the nodeUsage map to the search
		path := a.findShortestPenaltyPath(net, start, end, nodeUsage)

		if path == nil || len(path) < 2 {
			break // No more paths possible
		}

		candidates = append(candidates, path)

		// "Soft Block": Increase the penalty for these nodes
		// so the next search tries to avoid them
		for _, station := range path {
			if station != start && station != end {
				nodeUsage[station] += 1
			}
		}
	}
	return candidates
}

// Find shortest path using Dijkstra (A* with h=0)
func (a AStar) findShortestPath(net *Network, start, end string, usedEdges, unavailable map[string]bool) Path {
	// Priority queue for exploring stations
	pq := &PriorityQueue{}
	heap.Init(pq)

	// Start with the starting station
	heap.Push(pq, &Item{Name: start, Priority: 0})

	// Track the path taken to reach each station
	cameFrom := make(map[string]string)

	// Track the best known cost to reach each station
	gScore := map[string]int{start: 0}

	// Track which stations we've already fully processed
	// This prevents infinite loops from duplicate heap entries
	visited := make(map[string]bool)

	// Main search loop
	for pq.Len() > 0 {
		current := heap.Pop(pq).(*Item).Name

		// Skip if we already processed this station
		// (can happen due to duplicate entries in heap)
		if visited[current] {
			continue
		}
		visited[current] = true

		// Found the goal!
		if current == end {
			return a.reconstructPath(cameFrom, start, end)
		}

		// Explore all neighbors
		for _, next := range net.Conns[current] {
			// Check if this edge has been used
			edgeKey := current + "->" + next
			if usedEdges[edgeKey] {
				continue
			}

			// Skip blocked stations
			if unavailable[next] {
				continue
			}

			// Skip already visited stations
			if visited[next] {
				continue
			}

			// Calculate cost to reach this neighbor
			tentative := gScore[current] + 1

			// Only update if this is a better path
			oldScore, exists := gScore[next]
			if !exists || tentative < oldScore {
				gScore[next] = tentative
				cameFrom[next] = current

				// Calculate priority (f-score)
				priority := tentative
				if a.UseHeuristic {
					// A* mode: f = g + h
					h := manhattan(
						net.Stations[next].X, net.Stations[next].Y,
						net.Stations[end].X, net.Stations[end].Y,
					)
					priority = tentative + h
				}
				// Otherwise Dijkstra mode: f = g (h = 0)

				heap.Push(pq, &Item{Name: next, Priority: priority})
			}
		}
	}

	return nil // No path found
}

// Reconstruct the path by following cameFrom backwards
func (a AStar) reconstructPath(came map[string]string, start, end string) Path {
	path := []string{}
	curr := end

	// Walk backwards from end to start
	for curr != start {
		path = append([]string{curr}, path...)
		curr = came[curr]
	}
	path = append([]string{start}, path...)

	return path
}

// Manhattan distance heuristic
func manhattan(x1, y1, x2, y2 int) int {
	dx := x1 - x2
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y2
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

/* Priority Queue Implementation */

type Item struct {
	Name     string // Station name
	Priority int    // Cost (g-score in Dijkstra mode)
	index    int    // Position in heap
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Priority < pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	item := x.(*Item)
	item.index = len(*pq)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}
