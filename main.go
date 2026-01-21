package main

import (
	"container/heap" // needed for a* algorithm later
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
)

func main() {
	// load network path, start station, end station, number of trains to userArgs
	userArgs := config.Load()
	// load stations & connections to network struct
	network, err := network.Load(userArgs.Network)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	/* harrin testit */

	//fmt.Println(network.Conns)
	//fmt.Println(network.Stations)

	testStart := Point{1, 2}
	testEnd := Point{4, 7}

	fmt.Println("Test AStar:")

	path := AStar(testStart, testEnd)

	if path != nil {
		fmt.Printf("Path found. Length: %d steps \n", len(path)-1)

		for _, p := range path {
			fmt.Printf("(%d, %d) -> ", p.X, p.Y)
		}
		fmt.Println("Goal")
	} else {
		fmt.Println("No path found.")

	}

	/* harrin testit päättyy */
}

// HARRIN ALGORITMiN ROMUT

// need to convert negatives to positive integer for math.Abs in order to avoid using floats (+speed)
func absolutist(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

/* Return distance using Manhattan heuristics: |x1 - x2| + |y1 - y2| */
func manhattan(a, b Point) int {
	return absolutist(a.X-b.X) + absolutist(a.Y-b.Y)
}

func AStar(start, end Point) []Point {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	heap.Push(&pq, &Item{point: start, priority: 0})

	cameFrom := make(map[Point]Point)

	gScore := make(map[Point]int)
	gScore[start] = 0
	fmt.Println("aStar")
	for pq.Len() > 0 {
		// get the top-item, which also is the lowest lowest fpoint item
		current := heap.Pop(&pq).(*Item).point

		// if we got to end return best path (found so far) to it
		if current == end {
			fmt.Println("curr == end")
			return makePath(cameFrom, current)
		}

		neighbors := []Point{{current.X + 1, current.Y}, {current.X - 1, current.Y},
			{current.X, current.Y + 1}, {current.X, current.Y - 1}}

		for _, next := range neighbors {

			// calculate new g_cost
			newG := gScore[current] + 1

			if val, ok := gScore[next]; !ok || newG < val {
				gScore[next] = newG
				fCost := newG + manhattan(next, end)
				heap.Push(&pq, &Item{point: next, priority: fCost})
				cameFrom[next] = current
			}
		}
	}
	return nil // no path found
}

func makePath(cameFrom map[Point]Point, current Point) []Point {
	fmt.Println("makePath")
	path := []Point{current}
	for {
		parent, ok := cameFrom[current]
		if !ok {
			break
		}
		path = append([]Point{parent}, path...)
		current = parent
	}
	return path
}

// Point = Station.. add coordinates to network
type Point struct {
	//name string
	X int
	Y int
}

// priority queue item
type Item struct {
	point    Point
	priority int // f_cost = cost from start (g) + h
	index    int
}

type PriorityQueue []*Item

// (pq PriorityQueue) Is a receiver, needed for the heap package. Makes this a attached method: called with . notation ie. pq.Swap
func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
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

/* Harrin algoritmi päättyy */
