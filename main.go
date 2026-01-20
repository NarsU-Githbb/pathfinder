
package main

import (
	"fmt"
	"os"
	"pathfinder/config"
	"pathfinder/network"
	"pathfinder/program"
)

func main() {
	// load network path, start station, end station, number of trains to userArgs
	userArgs := config.Load()
	// load stations & connections to network struct
	net, err := network.Load(userArgs.Network)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	//use information in simulation.go
sim,err := program.moveLogic(net, config)

if err != nil {
	fmt.Println(err)
	os.Exit(1)
}

	fmt.Println(net.Conns)
	fmt.Println(net.Stations)
}
