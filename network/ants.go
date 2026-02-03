package network

import (
	"math"
	"math/rand"
	"time"
)

type AntColony struct {
	Trains     int
	Iterations int
	AntCount   int
	Decay      float64
}

type Ant struct {
	Current  string
	Path     []string
	Visited  map[string]bool
	Finished bool
}

// INFO name satisfies the pathfinder interface
func (ac AntColony) Name() string {
	return "Ant Colony"
}

// INFO findpaths runs the colony multiple times epochs to find the best set of disjoint paths
// INFO it trades a little cpu time to find a more efficient solution fewer turns
func (ac AntColony) FindPaths(net *Network, start, end string) []Path {
	rand.Seed(time.Now().UnixNano())

	// INFO run 10 full attempts to find the best combination
	const attempts = 10

	var bestSolution []Path
	var bestMaxLen = math.MaxInt64

	for i := 0; i < attempts; i++ {
		// INFO try to build a solution set for this attempt
		currentSolution := ac.buildSolutionSet(net, start, end)

		if len(currentSolution) == 0 {
			continue
		}

		// INFO evaluate how good is this solution
		// INFO we measure goodness by the length of the longest path turn count
		maxLen := 0
		for _, p := range currentSolution {
			if len(p) > maxLen {
				maxLen = len(p)
			}
		}

		// INFO keep the best set found so far
		// INFO priority 1 more paths is generally better throughput
		// INFO priority 2 shorter longest path is better speed
		if len(currentSolution) > len(bestSolution) {
			bestSolution = currentSolution
			bestMaxLen = maxLen
		} else if len(currentSolution) == len(bestSolution) {
			if maxLen < bestMaxLen {
				bestSolution = currentSolution
				bestMaxLen = maxLen
			}
		}
	}

	return bestSolution
}

// INFO buildsolutionset finds disjoint paths using the find block repeat strategy
func (ac AntColony) buildSolutionSet(originalNet *Network, start, end string) []Path {
	var solution []Path
	// INFO work on a copy so we can destroy connections without breaking the next attempt
	workingNet := ac.copyNetwork(originalNet)

	for {
		// INFO run ants to find one path on the current map
		path := ac.findSinglePath(workingNet, start, end)
		if len(path) == 0 {
			break
		}

		solution = append(solution, path)

		// INFO remove this path from the map so the next ants must find a new route
		ac.blockPath(workingNet, path, start, end)
	}
	return solution
}

// INFO findsinglepath runs the standard aco algorithm to find one optimal path
func (ac AntColony) findSinglePath(net *Network, start, end string) Path {
	pheromones := make(map[string]float64)

	// INFO initialize pheromones
	for station, neighbors := range net.Conns {
		for _, neighbor := range neighbors {
			pheromones[station+"->"+neighbor] = 1.0
		}
	}

	var bestGlobalPath Path
	minLen := math.MaxInt64

	for i := 0; i < ac.Iterations; i++ {
		var iterationPaths []Path

		for j := 0; j < ac.AntCount; j++ {
			ant := Ant{
				Current: start,
				Path:    []string{start},
				Visited: map[string]bool{start: true},
			}

			// INFO walk
			for ant.Current != end {
				next := ac.pickNextStation(ant, net, end, pheromones)
				if next == "" {
					break // INFO stuck
				}
				ant.Path = append(ant.Path, next)
				ant.Visited[next] = true
				ant.Current = next
			}

			if ant.Current == end {
				iterationPaths = append(iterationPaths, ant.Path)
				if len(ant.Path) < minLen {
					minLen = len(ant.Path)
					bestGlobalPath = ant.Path
				}
			}
		}

		// INFO evaporation
		for edge := range pheromones {
			pheromones[edge] *= (1.0 - ac.Decay)
		}

		// INFO reinforcement
		for _, p := range iterationPaths {
			contribution := 5.0 / float64(len(p))
			for k := 0; k < len(p)-1; k++ {
				pheromones[p[k]+"->"+p[k+1]] += contribution
			}
		}
	}

	return bestGlobalPath
}

func (ac AntColony) pickNextStation(ant Ant, net *Network, end string, pheromones map[string]float64) string {
	neighbors := net.Conns[ant.Current]
	var candidates []string
	var scores []float64
	var totalScore float64

	for _, nb := range neighbors {
		if !ant.Visited[nb] {
			p := pheromones[ant.Current+"->"+nb]

			// INFO relaxed heuristic
			// INFO we use power 1.0 for distance instead of 2.0
			// INFO this encourages ants to explore slightly longer paths which is critical for finding better disjoint combinations
			dist := ac.getDistance(net.Stations[nb], net.Stations[end])
			d := 1.0 / dist

			score := math.Pow(p, 1.0) * math.Pow(d, 1.0)

			candidates = append(candidates, nb)
			scores = append(scores, score)
			totalScore += score
		}
	}

	if len(candidates) == 0 {
		return ""
	}

	// INFO roulette wheel selection
	r := rand.Float64() * totalScore
	currentSum := 0.0
	for i, s := range scores {
		currentSum += s
		if r <= currentSum {
			return candidates[i]
		}
	}

	return candidates[0]
}

func (ac AntColony) getDistance(s1, s2 *Station) float64 {
	dx := float64(s1.X - s2.X)
	dy := float64(s1.Y - s2.Y)
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist == 0 {
		return 0.1
	}
	return dist
}

func (ac AntColony) copyNetwork(net *Network) *Network {
	newNet := &Network{
		Stations: net.Stations,
		Conns:    make(map[string][]string),
	}
	for k, v := range net.Conns {
		newNet.Conns[k] = append([]string{}, v...)
	}
	return newNet
}

func (ac AntColony) blockPath(net *Network, path []string, start, end string) {
	// INFO remove intermediate stations
	for _, station := range path {
		if station == start || station == end {
			continue
		}
		delete(net.Conns, station)
		for s, neighbors := range net.Conns {
			var newNeighbors []string
			for _, n := range neighbors {
				if n != station {
					newNeighbors = append(newNeighbors, n)
				}
			}
			net.Conns[s] = newNeighbors
		}
	}

	// INFO handle direct connections start neighbor
	// INFO we must remove the specific link used from start and to end
	if len(path) >= 2 {
		firstStep := path[1]
		lastStep := path[len(path)-2]

		// INFO remove link from start
		if neighbors, ok := net.Conns[start]; ok {
			var newNeighbors []string
			for _, n := range neighbors {
				if n != firstStep {
					newNeighbors = append(newNeighbors, n)
				}
			}
			net.Conns[start] = newNeighbors
		}

		// INFO remove link to end
		if neighbors, ok := net.Conns[end]; ok {
			var newNeighbors []string
			for _, n := range neighbors {
				if n != lastStep {
					newNeighbors = append(newNeighbors, n)
				}
			}
			net.Conns[end] = newNeighbors
		}
	}
}
