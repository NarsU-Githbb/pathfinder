package network

import (
	"math"
	"pathfinder/simulation"
	"sort"
)

// INFO implement BFS and add trains so BFS can decide on efficent path copunt
type BFS struct {
	Trains int
}

func (b BFS) Name() string {
	return "BFS"
}

// INFO find most efficent set of node disjoint path
func (b BFS) FindPaths(net *Network, start, end string) []Path {
	//INFO find all possible disjointpaths useing greedy approach
	allPaths := b.findAllDisjointPaths(net, start, end)
	//INFO if traincount not know, return everything found
	if b.Trains <= 0 {
		return allPaths
	}
	//INFO select best set of paths
	return b.filteredBestPaths(allPaths, start, end)
}

// INFO find shortes path and mark nodes as used
func (b BFS) findAllDisjointPaths(net *Network, start, end string) []Path {
	var paths []Path
	//INFO keep track of used stations, not start and end
	unavaidable := make(map[string]bool)
	usedEdges := make(map[string]bool)

	for {
		//INFO fin d shortes path in current graph
		path := b.findShortestPath(net, start, end, usedEdges, unavaidable)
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

// INFO bfsearch + respect unavaidable
func (b BFS) findShortestPath(net *Network, start, end string, usedEdges, unavaidable map[string]bool) []string {
	queue := []string{start}
	//INFO visited tracks nodes, in this search only!
	visited := make(map[string]bool)
	visited[start] = true

	//INFO for reconstruction of path
	cameFrom := make(map[string]string)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			break
		}
		//INFO hey guys, check out the neighbors
		for _, next := range net.Conns[current] {
			//INFO skip if node used aka unavaidable
			check := current + "->" + next
			if unavaidable[next] || usedEdges[check] {
				continue
			}
			//INFO if already visited
			if !visited[next] {
				visited[next] = true
				cameFrom[next] = current
				queue = append(queue, next)
			}
		}
	}
	//INFO if end not reached
	if _, reached := visited[end]; !reached {
		return nil
	}
	//INFO reconstructing path backwards
	path := []string{}
	curr := end
	for curr != start {
		path = append([]string{curr}, path...)
		curr = cameFrom[curr]
	}
	path = append([]string{start}, path...)
	return path
}

// INFO how many found paths should be used
func (b BFS) filteredBestPaths(paths []Path, start, end string) []Path {
	if len(paths) == 0 {
		return paths
	}
	//INFO sort by leng
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})
	bestNumPaths := 1
	minTurns := math.MaxInt32

	//INFO try using 1,2,3 top best ones
	for k := 1; k <= len(paths); k++ {
		subset := paths[:k]

		simPaths := make([]simulation.Path, len(subset))
		for i, p := range subset {
			simPaths[i] = simulation.Path(p)
		}

		//INFO formula used tu estimate last trains arrival (Trains + TotalPathLengths) / NumPaths
		turns := simulation.SimulateTurns(simPaths, b.Trains, start, end)

		if turns < minTurns {
			minTurns = turns
			bestNumPaths = k
		} else {
			//INFO if adding next path adds more time, stop here
			break
		}
	}

	return paths[:bestNumPaths]
}
