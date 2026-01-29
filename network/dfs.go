package network

import (
	"pathfinder/simulation"
	"sort"
)

type DFS struct {
	Trains int
}

func (d DFS) Name() string {
	return "DFS"
}

// find many paths using dfs, then filter best disjoint subset
func (d DFS) FindPaths(net *Network, start, end string) []Path {
	// Find all reasonable paths using DFS
	allPaths := d.findAllPathsDFS(net, start, end)

	if len(allPaths) == 0 {
		return nil
	}

	// Sort by length (shortest first)
	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	// Filter to get best disjoint subset
	disjointPaths := d.filterDisjoint(allPaths, start, end)

	if d.Trains <= 0 || len(disjointPaths) == 0 {
		return disjointPaths
	}

	// Use simulation to find optimal number of paths
	return d.bestPathsSimulation(disjointPaths, start, end)
}

// findAllPathsDFS finds many paths using depth-first search with length limits
func (d DFS) findAllPathsDFS(net *Network, start, end string) []Path {
	// Calculate shortest path length using BFS
	shortest := d.bfsDistance(net, start, end)
	if shortest == -1 {
		return nil
	}

	// maLen set a reasonable max length for the paths depending how many trains there are
	maxLen := shortest + min(10, d.Trains/shortest)
	maxPaths := 1000 // Limit total paths to avoid explosion

	visited := make(map[string]bool)
	currentPath := []string{}
	var allPaths []Path

	var dfs func(station string, depth int)
	dfs = func(station string, depth int) {
		// Stop conditions
		if len(allPaths) >= maxPaths || depth > maxLen {
			return
		}

		visited[station] = true
		currentPath = append(currentPath, station)

		// Found a path to the end
		if station == end {
			path := make(Path, len(currentPath))
			copy(path, currentPath)
			allPaths = append(allPaths, path)

			visited[station] = false
			currentPath = currentPath[:len(currentPath)-1]
			return
		}

		// Explore neighbors
		for _, next := range net.Conns[station] {
			if !visited[next] {
				dfs(next, depth+1)
				if len(allPaths) >= maxPaths {
					break
				}
			}
		}

		visited[station] = false
		currentPath = currentPath[:len(currentPath)-1]
	}

	dfs(start, 0)
	return allPaths
}

// bfsDistance calculates shortest path length between start and end
func (d DFS) bfsDistance(net *Network, start, end string) int {
	if start == end {
		return 0
	}

	queue := []string{start}
	visited := make(map[string]bool)
	dist := make(map[string]int)

	visited[start] = true
	dist[start] = 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			return dist[end]
		}

		for _, neighbor := range net.Conns[current] {
			if !visited[neighbor] {
				visited[neighbor] = true
				dist[neighbor] = dist[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return -1 // No path found
}

// filterDisjoint selects the best subset of disjoint paths
// Uses DFS to try all combinations and picks the one with most paths and least total cost
func (d DFS) filterDisjoint(paths []Path, start, end string) []Path {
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

// bestPathsSimulation finds optimal number of paths using simulation
func (d DFS) bestPathsSimulation(paths []Path, start, end string) []Path {
	if len(paths) == 0 {
		return paths
	}

	bestTurns := int(^uint(0) >> 1)
	bestK := 1

	for k := 1; k <= len(paths); k++ {
		subset := paths[:k]

		simPaths := make([]simulation.Path, len(subset))
		for i, p := range subset {
			simPaths[i] = simulation.Path(p)
		}

		turns := simulation.SimulateTurns(simPaths, d.Trains, start, end)

		if turns < bestTurns {
			bestTurns = turns
			bestK = k
		}
	}

	return paths[:bestK]
}
