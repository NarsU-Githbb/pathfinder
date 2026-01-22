package network

import "container/heap" //A heap is a tree with the property that each node is the minimum-valued node in its subtree.
// Push adds items while Pop removes the highest-priority item from the queue

type GridLocation struct { //implement station struct here
	X, Y int
}

type Item struct {
	name string 
	priority float64 //determines which node to process next
}

// PriorityQueue implements heap.Interface and holds Items.
// The Go container/heap package will be used to turn this into a min-heap, which means the element with the lowest priority is always processed first.
type PriorityQueue []*Item

// Helper function that deletes negative number if needed
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func heuristic(a, b GridLocation) float64 {
	distance := abs(a.X-b.X) + abs(a.Y-b.Y)
	return float64(distance)
} //Heuristic Function (only needed for the bonus points as cordinates not needed) 

func main() {
nowAt := GridLocation//{item.name} <--needs to overwrite at every turn
goal := GridLocation//{item.name}
}

func algorithm(net *Network, start string, end string) []Path {

//https://pkg.go.dev/container/heap - study study study
//not sure if pq is build-in thing or needed to be established
	func (pq PriorityQueue) Len() int           { return len(pq) }
	func (pq PriorityQueue) Less(i, j int) bool { return pq[i].priority < pq[j].priority } // Min-heap
	func (pq PriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
	
	func (pq *PriorityQueue) Push(x any) {
		item := x.(*Item)
		*pq = append(*pq, item)
	}
	
	func (pq *PriorityQueue) Pop() any {
		// Step 1: Create a local copy of the PriorityQueue.
		old := *pq
		// Step 2: Get the length of the priority queue.
		n := len(old)
		// Step 3: Grab the last element (the item with the highest priority, i.e., the one to be popped).
		item := old[n-1]
		// Step 4: Modify the original PriorityQueue to remove the last item.
		*pq = append(old[:n-1])
		// Step 5: Return the item that was popped.
		return item
	}

//https://www.redblobgames.com/pathfinding/a-star/introduction.html <--check the visual presentations again
// Initialize structures
frontier := &PriorityQueue{} //The frontier holds nodes that are yet to be explored, ordered by their priority (or cost).
heap.Init(frontier)

// came_from: dict[Location, Optional[Location]]
cameFrom := make(map[string]string)

// cost_so_far: dict[Location, float] <--not sure if needed without using cordinates
costSoFar := make(map[string]float64)

// Initial values
heap.Push(frontier, &Item{name: start, priority: 0})
cameFrom[start] = ""
costSoFar[start] = 0

//The main loop that needs to be implemented in main
for frontier.Len() > 0 { 
	item := heap.Pop(frontier).(*Item)
    currentNode := item.name 

    if currentNode == goal {
        break
    }


}

for _, nxt := range net.Neighbors(nowAt) {
	// Convert next to a string for consistency in the maps.
	nxtAsString := fmt.Sprintf("%d,%d", nxt.X, nxt.Y)

	newCost := costSoFar[current] + 1 // Assuming that cost of moving to a neighbor is 1 (change if not).
			
			// If we haven't visited this node yet or we found a cheaper path, update.
			//!exists = Haven't visited node so far or we’ve found a cheaper way to get to that node, so we update it.
			if _, exists := costSoFar[nxtAsString]; !exists || newCost < costSoFar[nxtAsString] {
				costSoFar[nxtAsString] = newCost
				priority := newCost + heuristic(nxt, goal)
				heap.Push(frontier, &Item{name: nextStr, priority: priority})
				cameFrom[nxtAsString] = currentLoc
			}
		}

// Reconstruct the path from cameFrom.
var path []GridLocation
current := fmt.Sprintf("%d,%d", goal.X, goal.Y)
for current != "" {
	var loc GridLocation
	fmt.Sscanf(current, "%d,%d", & loc.X, &loc.Y)
	path = append([]GridLocation{loc}, path...)
	current = fmt.Sprintf("%d,%d", cameFrom[current].X, cameFrom[current].Y)
}

// Return the path from start to goal.
return path
}

//tasks still needed:

//Get the neighboring stations of the current station.

//Update their costs and priorities.

//Push them into the frontier if they haven't been visited or if a better path is found.

// How to stop trains for moving if the station is occupied

//python example from redblob:

//for next in graph.neighbors(current):
//new_cost = cost_so_far[current] + graph.cost(current, next)
//if next not in cost_so_far or new_cost < cost_so_far[next]:
//	cost_so_far[next] = new_cost
//	priority = new_cost + heuristic(next, goal)
//	frontier.put(next, priority)
//	came_from[next] = current
//return came_from, cost_so_far



//fixes needed:

//1. Check all the other files & update with proper variables 
//2. GridLocation vs. Location??? 