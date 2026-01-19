package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
)

func main() {
	// load network path, start station, end station, number of trains to userArgs
	userArgs := config.Load()
	// load stations & connections to network struct
	//FIX renamed to net from network, was confusing go, because of same package name
	net, err := network.Load(userArgs.Network)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// INFO check that conditions are met

	if !net.HasStation(userArgs.Start) {
		fmt.Println("Error: start station not found", userArgs.Start)
		os.Exit(1)
	}
	if !net.HasStation(userArgs.End) {
		fmt.Println("Error: end station not fopund:", userArgs.End)
		os.Exit(1)
	}
	if userArgs.Start == userArgs.End {
		fmt.Println("Error: start and end station are the same")
	}

	var pf network.Pathfinder
	pf = network.BFS{}

	paths := pf.FindPaths(net, userArgs.Start, userArgs.End)
	if len(paths) == 0 {
		fmt.Println("No path found")
		os.Exit(1)
	}

	fmt.Println(net.Conns)
	fmt.Println(net.Stations)

}
