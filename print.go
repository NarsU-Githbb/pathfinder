package main

import (
	"fmt"
	"pathfinder/simulation"
	"strings"
)

// INFO ansi color codes
// INFO add bold variants to double palette size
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

// INFO display ranked results table
func printInfo(results []Result, bestResult Result) {
	fmt.Println("\n" + Bold + "🏆 RACE RESULTS 🏆" + Reset)
	fmt.Println(strings.Repeat("-", 45))

	for i, res := range results {
		rank := ""
		// INFO check for ties with the previous result
		// INFO if turns are equal to the person above me share their rank
		if i > 0 && res.Turns == results[i-1].Turns {
			// INFO grab the same rank string but keep the row
			// INFO this is a visual trick to show they are equal
			if results[i-1].Turns == results[0].Turns {
				rank = "🥇 1st"
			} else {
				rank = "   -"
			}
		} else {
			// INFO standard ranking logic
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
		}

		// INFO force rank to be 1st if they match the winner turns exactly
		// INFO this overrides logic above to ensure everyone with best turns gets gold
		if res.Turns == bestResult.Turns {
			rank = "🥇 1st"
		} else if i == 1 && res.Turns > bestResult.Turns {
			rank = "🥈 2nd"
		} else if i == 2 && res.Turns > results[1].Turns {
			rank = "🥉 3rd"
		}

		// INFO color code efficiency
		// INFO green if best turns red if slower
		turnColor := Green
		if res.Turns > bestResult.Turns {
			turnColor = Red
		}

		fmt.Printf("%-8s: %s%s%s\n", rank, Bold, res.Name, Reset)
		fmt.Printf("   Turns    : %s%d%s\n", turnColor, res.Turns, Reset)
		fmt.Printf("   Runtime  : %s\n", res.Duration)
		fmt.Println(strings.Repeat("-", 45))
	}
}

// INFO display standard winner line
func printWinners(results []Result, bestResult Result, prettyMode bool) {
	var winners []string
	for _, r := range results {
		if r.Turns == bestResult.Turns {
			winners = append(winners, r.Name)
		}
	}

	if prettyMode {
		fmt.Printf("\n%sWinner is: %s%s\n\n", Bold, strings.Join(winners, " & "), Reset)
	} else {
		fmt.Printf("Winner is: %s\n", strings.Join(winners, " & "))
	}
}

// INFO format and print train movements with or without colors
func printMoves(moves [][]simulation.Move, useColor bool) {
	// INFO expand palette to 12 distinct colors for unique t1 through t10
	colorList := []string{
		Red, Green, Yellow, Blue, Purple, Cyan,
		BoldRed, BoldGreen, BoldYellow, BoldBlue, BoldPurple, BoldCyan,
	}

	for _, moveRow := range moves {
		line := []string{}
		for _, m := range moveRow {
			if useColor {
				// INFO use trainid minus 1 for zero based color index
				colorIndex := (m.TrainID - 1) % len(colorList)
				color := colorList[colorIndex]
				formattedMove := fmt.Sprintf("%sT%d-%s%s", color, m.TrainID, m.Station, Reset)
				line = append(line, formattedMove)
			} else {
				// INFO print plain text for standard output
				formattedMove := fmt.Sprintf("T%d-%s", m.TrainID, m.Station)
				line = append(line, formattedMove)
			}
		}
		fmt.Println(strings.Join(line, " "))
	}
}
