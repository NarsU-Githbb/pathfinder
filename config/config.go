package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Network  string
	Start    string
	End      string
	Trains   int
	Timer    bool
	ShowInfo bool // INFO added boolean for info flag
}

func Load() *Config {
	if len(os.Args) == 2 && (strings.ToLower(os.Args[1]) == "-help" || strings.ToLower(os.Args[1]) == "-h") {
		printHelp()
		os.Exit(0)
	}

	if len(os.Args) < 5 {
		fmt.Println("Usage: go run . <network> <start> <end> <trains>")
		os.Exit(1)
	}

	timer := false
	showInfo := false // INFO initialize variable for info flag

	// INFO parse optional arguments allowing for both timer and info in any order
	if len(os.Args) > 5 {
		for i := 5; i < len(os.Args); i++ {
			arg := strings.ToLower(os.Args[i])
			if arg == "-timer" {
				timer = true
			} else if arg == "-info" { // INFO check if argument matches info flag
				showInfo = true
			} else {
				fmt.Println("Error: too many arguments")
				os.Exit(1)
			}
		}
	}

	network := os.Args[1]
	start := os.Args[2]
	end := os.Args[3]

	trains, err := strconv.Atoi(os.Args[4])
	if err != nil || trains < 1 {
		fmt.Println("Error: Number of trains must be a positive number")
		os.Exit(1)
	}

	return &Config{
		Network:  network,
		Start:    start,
		End:      end,
		Trains:   trains,
		Timer:    timer,
		ShowInfo: showInfo, // INFO map the parsed flag to the config struct
	}
}

func printHelp() {
	usage := `     ***************************** Program Usage   *******************************

Basic usage:
    go run main.go <path-to-file.map> <startStation> <endStation> <number of trains>

Options:
    -help   Print this help
    -timer  add this as last argument to enable timer
    -info   add this flag to show detailed race results and rankings

Examples:
    go run main.go -help                            <- Print this help
    go run main.go "./data/one-six.map" two six 4   <- Run 4 trains from station two -> six on one-six.map
    go run main.go "./data/ant_map.map" start end 20 -info  <- Run with detailed stats
    ./runTests.sh                                   <- Run test script, which runs all required map tests
    bash runTests.sh                                <- Alternative way of running the script
    `
	fmt.Println(usage)
}