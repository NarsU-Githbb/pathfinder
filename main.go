package main

import (
	"fmt"
	"pathfinder/config"
)

func main() {
	userArgs := config.Load()

	fmt.Println(userArgs.Network)
	fmt.Println(userArgs.Start)
	fmt.Println(userArgs.End)
	fmt.Println(userArgs.Trains)
}
