package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
	"pathfinder/simulation"
	"sort"
	"strings"
	"time"
)

// INFO ansi color codes for pretty output
// INFO added bold variants to double the palette size
const (
	Reset      = "\033[0m"
	Red        = "\033[31m"
	Green      = "\033[32m"
	Yellow     = "\033[33m"
	Blue       = "\033[34m"
	Purple     = "\033[35m"
	Cyan       = "\033[36m"
	Gray       = "\033[37m"
	Bold       = "\033[1m"
	BoldRed    = "\033[1;31m"
	BoldGreen  = "\033[1;32m"
	BoldYellow = "\033[1;33m"
	BoldBlue   = "\033[1;34m"
	BoldPurple = "\033[1;35m"
	BoldCyan   = "\033[1;36m"
)

type Result struct {
	Name     string
	Turns    int
	Duration time.Duration
	Moves    [][]simulation.Move
}

func main() {
	// INFO flag interception
	// INFO we scan for info and remove it from os args so config load doesnt crash
	showInfo := false
	var cleanArgs []string

	for _, arg := range os.Args {
		if arg == "-info" {
			showInfo = true
		} else {
			cleanArgs = append(cleanArgs, arg)
		}
	}
	os.Args = cleanArgs

	// INFO load configuration
	conf := config.Load()
	// INFO measure total runtime for the standard output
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
		// NOTE ensure antcolony is active
		network.AntColony{Trains: conf.Trains, Iterations: 20, AntCount: 10, Decay: 0.1},
	}

	var results []Result

	// INFO run the competition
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

	// INFO print rankings info mode
	if showInfo {
		fmt.Println("\n" + Bold + "🏆 RACE RESULTS 🏆" + Reset)
		fmt.Println(strings.Repeat("-", 45))

		for i, res := range results {
			rank := ""
			switch i {
			case 0:
				rank = "🥇 1st"
			case 1:
				rank = "🥈 2nd"
			case 2:
				rank = "🥉 3rd"
			default:
				rank = fmt.Sprintf("%dth", i+1)
			}

			// INFO color code the efficiency
			// INFO green if it matches the best turns red if slower
			turnColor := Green
			if res.Turns > bestResult.Turns {
				turnColor = Red
			}

			fmt.Printf("%-8s: %s%s%s\n", rank, Bold, res.Name, Reset)
			// INFO apply color to the turn count number
			fmt.Printf("   Turns    : %s%d%s\n", turnColor, res.Turns, Reset)
			fmt.Printf("   Runtime  : %s\n", res.Duration)
			fmt.Println(strings.Repeat("-", 45))
		}

		// INFO winner line for compatibility
		var winners []string
		for _, r := range results {
			if r.Turns == bestResult.Turns {
				winners = append(winners, r.Name)
			}
		}
		fmt.Printf("\nWinner is: %s%s%s\n\n", Bold, strings.Join(winners, " & "), Reset)
	} else {
		// INFO standard output
		var winners []string
		for _, r := range results {
			if r.Turns == bestResult.Turns {
				winners = append(winners, r.Name)
			}
		}
		fmt.Printf("Winner is: %s\n", strings.Join(winners, " & "))
	}

	// INFO print moves with improved colors
	// INFO expanded palette to 12 distinct colors so t1 t10 are all unique
	colorList := []string{
		Red, Green, Yellow, Blue, Purple, Cyan,
		BoldRed, BoldGreen, BoldYellow, BoldBlue, BoldPurple, BoldCyan,
	}

	for _, moveRow := range bestResult.Moves {
		line := []string{}
		for _, m := range moveRow {
			// INFO using trainid minus 1 makes t1 use index 0 red t2 index 1 green etc
			colorIndex := (m.TrainID - 1) % len(colorList)
			color := colorList[colorIndex]

			formattedMove := fmt.Sprintf("%sT%d-%s%s", color, m.TrainID, m.Station, Reset)
			line = append(line, formattedMove)
		}
		fmt.Println(strings.Join(line, " "))
	}

	if !showInfo {
		elapsed := time.Since(startTime)
		fmt.Fprintf(os.Stderr, "Runtime: %s\n", elapsed)
	}
}