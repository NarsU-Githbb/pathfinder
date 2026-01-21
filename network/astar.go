package network

import (
	"container/heap"
	"math"
	"sort"
)

type AStar struct {
	Trains int
}

func (a AStar) Name() string {
	return "A*"
}

func (a AStar) FindPaths(net *Network, start, end string) []Path {
	paths := a.findAllDisjointPaths(net, start, end)

	if a.Trains <= 0 {
		return paths
	}

	return a.bestPaths(paths)
}

func (a AStar) findAllDisjointPaths(net *Network, start, end string) []Path {
	var paths []Path
	unavailable := make(map[string]bool)

	for {
		path := a.findShortestPath(net, start, end, unavailable)
		if path == nil {
			break
		}
		paths = append(paths, path)

		// Mark intermediate nodes as unavailable
		for _, s := range path {
			if s != start && s != end {
				unavailable[s] = true
			}
		}
	}

	return paths
}

// Find shortest single path
func (a AStar) findShortestPath(net *Network, start, end string, unavailable map[string]bool) Path {
	pq := &PriorityQueue{}
	heap.Init(pq)

	heap.Push(pq, &Item{Name: start, Priority: 0})

	cameFrom := make(map[string]string)
	gScore := map[string]int{start: 0}

	for pq.Len() > 0 {
		current := heap.Pop(pq).(*Item).Name

		if current == end {
			return a.reconstructPath(cameFrom, start, end)
		}

		for _, next := range net.Conns[current] {

			// Skip disallowed nodes
			if unavailable[next] {
				continue
			}

			// Standard g-score update
			tentative := gScore[current] + 1

			oldScore, exists := gScore[next]
			if !exists || tentative < oldScore {
				gScore[next] = tentative

				// f = g + h
				f := tentative + manhattan(
					net.Stations[next].X, net.Stations[next].Y,
					net.Stations[end].X, net.Stations[end].Y,
				)

				heap.Push(pq, &Item{Name: next, Priority: f})
				cameFrom[next] = current
			}
		}
	}

	return nil // no path found
}

func (a AStar) reconstructPath(came map[string]string, start, end string) Path {
	path := []string{}
	curr := end

	for curr != start {
		path = append([]string{curr}, path...)
		curr = came[curr]
	}
	path = append([]string{start}, path...)

	return path
}

func (a AStar) bestPaths(paths []Path) []Path {
	if len(paths) == 0 {
		return paths
	}

	// Sort by length
	sort.Slice(paths, func(i, j int) bool {
		return len(paths[i]) < len(paths[j])
	})

	bestNum := 1
	minTurns := math.MaxInt32

	for k := 1; k <= len(paths); k++ {
		subset := paths[:k]

		total := 0
		for _, p := range subset {
			total += len(p) - 1
		}

		turns := (a.Trains + total) / k

		if turns <= minTurns {
			minTurns = turns
			bestNum = k
		} else {
			break
		}
	}

	return paths[:bestNum]
}

// using manhattan heuristics for A*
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

/*
// Point = Station.. add coordinates to network
type Point struct {
	//name string
	X int
	Y int
}
*/

// Go doens't have a priority queue, so we have to create one implementing heap interface
type Item struct {
	Name     string // station
	Priority int    // f-cost = gScore + h
	index    int
}

// the priorityqueue = slice of Items
type PriorityQueue []*Item

/* container/heap requires the PQ implements the heap.Interface: Len(), Less(i, j int), Swap(i, j int), Push(x any) and Pop any */
// (pq PriorityQueue) Is a receiver, needed for the heap package. Makes this a attached method: called with . notation ie. heap.Swap(pq, ...)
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

// pop the smallest priority item
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}
