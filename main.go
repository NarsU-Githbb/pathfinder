package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
	"pathfinder/simulation"
	visualization "pathfinder/visuals"
	"sort"
	"strings"
	"time"
)

// INFO result struct stores algorithm performance
type Result struct {
	Name     string
	Turns    int
	Duration time.Duration
	Moves    [][]simulation.Move
}

func main() {
	// CONFLIKTIVARA
	// conf := config.Load()

	// if conf.Timer {
	// 	startTime := time.Now()
	// 	defer func() {
	// 		elapsed := time.Since(startTime)
	// 		fmt.Fprintf(os.Stderr, "Runtime: %s\n", elapsed)
	// 	}()
	// }
	// INFO load configuration
	// INFO config load handles info flag natively
	conf := config.Load()
	startTime := time.Now()

	net, err := network.Load(conf.Network)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	startStation := strings.ToLower(conf.Start)
	endStation := strings.ToLower(conf.End)

	if !net.HasStation(startStation) {
		fmt.Fprintf(os.Stderr, "Error: start station '%s' not found\n", startStation)
		os.Exit(1)
	}
	if !net.HasStation(endStation) {
		fmt.Fprintf(os.Stderr, "Error: end station '%s' not found\n", endStation)
		os.Exit(1)
	}
	if startStation == endStation {
		fmt.Fprintln(os.Stderr, "Error: start and end station are the same")
		os.Exit(1)
	}

	// INFO define competitors
	contestants := []network.Pathfinder{
		network.BFS{Trains: conf.Trains},
		network.DFS{Trains: conf.Trains},
		// INFO ensure ant colony is active
		network.AntColony{Trains: conf.Trains, Iterations: 20, AntCount: 10, Decay: 0.1},
	}

	var results []Result

	// INFO run competition
	for _, algo := range contestants {
		// INFO measure individual runtime
		algoStart := time.Now()
		paths := algo.FindPaths(net, startStation, endStation)

		if len(paths) == 0 {
			continue
		}

		simPaths := make([]simulation.Path, len(paths))
		for i, p := range paths {
			simPaths[i] = simulation.Path(p)
		}

		moves := simulation.Schedule(simPaths, conf.Trains, startStation, endStation)
		algoDuration := time.Since(algoStart)

		results = append(results, Result{
			Name:     algo.Name(),
			Turns:    len(moves),
			Duration: algoDuration,
			Moves:    moves,
		})
	}

	if len(results) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no path found between start and end stations")
		os.Exit(1)
	}

	// INFO sort results
	sort.Slice(results, func(i, j int) bool {
		if results[i].Turns != results[j].Turns {
			return results[i].Turns < results[j].Turns
		}
		return results[i].Duration < results[j].Duration
	})

	bestResult := results[0]

	// INFO print output using helper functions
	if conf.ShowInfo {
		printInfo(results, bestResult)
		// INFO print winners with formatting
		printWinners(results, bestResult, true)
	} else {
		// INFO print plain winners for test script
		printWinners(results, bestResult, false)
	}

	// INFO pass info flag to decide if colors should be used
	printMoves(bestResult.Moves, conf.ShowInfo)

	// INFO generate visualization
	// INFO use moves from winning algorithm
	fmt.Println("\nGenerating visualization...")
	err = visualization.GenerateStaticHTML(net, bestResult.Moves, startStation, "visualize.html")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to generate visualization: %v\n", err)
	} else {
		fmt.Println("Visualization saved to 'visualize.html'. Open it in your browser!")
	}

	// INFO print runtime to stderr if not in info mode
	if !conf.ShowInfo {
		elapsed := time.Since(startTime)
		fmt.Fprintf(os.Stderr, "Runtime: %s\n", elapsed)
	}
}
