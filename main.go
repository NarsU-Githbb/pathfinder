package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
	"pathfinder/simulation"
	"strings"
	"time"
)

func main() {
	//INFO loading cmd line arguments
	conf := config.Load()

	if conf.Timer {
		startTime := time.Now()
		defer func() {
			elapsed := time.Since(startTime)
			fmt.Fprintf(os.Stderr, "Runtime: %s\n", elapsed)
		}()
	}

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

	//INFO define the competition, A*, AnotherA* and BFS
	//fmt.Print(conf.Trains)
	contestance := []network.Pathfinder{
		//network.BFS{Trains: conf.Trains},
		//network.AnotherAStar{Trains: conf.Trains},
		//network.AStar{Trains: conf.Trains, UseHeuristic: true}, //UseHeuristic: True = A*, False = Dijikstra
		network.DFS{Trains: conf.Trains},
	}
	var bestMoves [][]simulation.Move
	//INFO initialize to Max int
	minTurn := int(^uint(0) >> 1)
	//DEBUG

	winnerName := ""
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

		//fmt.Print("running algo: ", algo.Name())
		//INFO run the simulation in memory to see efficency
		moves := simulation.Schedule(simPaths, conf.Trains, start, end)
		turnCount := len(moves)

		//INFO compare to previous best
		//INFO if lesser turns thats the winner
		if turnCount > 0 && turnCount < minTurn {
			minTurn = turnCount
			bestMoves = moves
			//DEBUG for bughuntting
			winnerName = algo.Name()
			fmt.Printf("Winner is: %s\n", winnerName)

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
	//INFO upgomming bonus feature
	/*
		fmt.Println("\nGenerating visualization...")
		err = visualization.GenerateStaticHTML(net, bestMoves, start, "visualize.html")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to generate visualization: %v\n", err)
		} else {
			fmt.Println("Visualization saved to 'visualize.html'. Open it in your browser!")
		}*/

	// Added timer for program runtime

	//elapsed := time.Since(startTime)
	//fmt.Fprintf(os.Stderr, "Runtime: %s\n", elapsed)
}
