
package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
<<<<<<< HEAD
	"pathfinder/program"
)

func main() {
	// load network path, start station, end station, number of trains to userArgs
	userArgs := config.Load()
	// load stations & connections to network struct
	net, err := network.Load(userArgs.Network)
=======
	"pathfinder/simulation"
	"strings"
)

func main() {
>>>>>>> dev

	//INFO loading cmd line arguments
	conf := config.Load()

	//INFO loading network map
	net, err := network.Load(conf.Network)
	//INFO using os.Stderr
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v/n", err)
		os.Exit(1)
	}
	//INFO normalize input
	start := strings.ToLower(conf.Start)
	end := strings.ToLower(conf.End)

	//INFO station validity check
	if !net.HasStation(start) {
		fmt.Fprintf(os.Stderr, "Error: start station '%s' not found\n", start)
		os.Exit(1)
	}
	if !net.HasStation(end) {
		fmt.Fprintf(os.Stderr, "Error: end station '%s' not found\n", end)
		os.Exit(1)
	}
	if start == end {
		fmt.Fprintln(os.Stderr, "Error: start and end station are the same")
		os.Exit(1)
	}

<<<<<<< HEAD
	//use information in simulation.go
sim,err := program.moveLogic(net, config)

if err != nil {
	fmt.Println(err)
	os.Exit(1)
}

	fmt.Println(net.Conns)
	fmt.Println(net.Stations)
=======
	//INFO define the competition, A*, greedy and bfs
	contestance := []network.Pathfinder{
		network.BFS{Trains: conf.Trains},
		//INFO just uncomment your's when you want to check functionality
		//networ.AStar{}
		//network.Greedy{}
	}
	var bestMoves [][]simulation.Move
	//INFO initialize to Max int
	minTurn := int(^uint(0) >> 1)
	//DEBUG
	//winnerName := ""
	//fmt.Printf("Winner is: %s\n", winnerName)

	//INFO competition loop

	foundAnyPath := false

	for _, algo := range contestance {
		//INFO check for best path of algorythm
		paths := algo.FindPaths(net, start, end)

		if len(paths) == 0 {
			continue
		}
		foundAnyPath = true

		//INFO convert to simulation format
		simPaths := make([]simulation.Path, len(paths))
		for i, p := range paths {
			simPaths[i] = simulation.Path(p)
		}

		//INFO run the simulation in memory to see efficency
		moves := simulation.Schedule(simPaths, conf.Trains, start, end)
		turnCount := len(moves)

		//INFO compare to previous best
		//INFO if lesser turns thats the winner
		if turnCount > 0 && turnCount < minTurn {
			minTurn = turnCount
			bestMoves = moves
			//DEBUG for bughuntting
			//winnerName = algo.Name()
		}
	}
	if !foundAnyPath {
		fmt.Fprintln(os.Stderr, "Error: no path found between start and end stations")
	}

	//INFO print only winning alogorith moves
	for _, moves := range bestMoves {
		line := []string{}
		for _, m := range moves {
			line = append(line, fmt.Sprintf("T%d-%s", m.TrainID, m.Station))

		}
		fmt.Println(strings.Join(line, " "))
	}

>>>>>>> dev
}
