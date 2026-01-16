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
	network, err := network.Load(userArgs.Network)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println(network.Conns)
	fmt.Println(network.Stations)
}
