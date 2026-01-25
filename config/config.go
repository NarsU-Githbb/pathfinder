package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Network string
	Start   string
	End     string
	Trains  int
}

func Load() *Config {
	if len(os.Args) < 5 {
		fmt.Println("Usage: go run . <network> <start> <end> <trains>")
		os.Exit(1)
	}

	if len(os.Args) > 5 {
		fmt.Println("Error: too many arguments")
		os.Exit(1)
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
		Network: network,
		Start:   start,
		End:     end,
		Trains:  trains,
	}
}
