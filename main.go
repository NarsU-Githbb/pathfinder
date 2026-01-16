package main

import (
	"bufio"
	"fmt"
	"os"
	"pathfinder/config"
	"strings"
)

func main() {
	// load network path, start station, end station, number of trains to userArgs
	userArgs := config.Load()

	// open the network file
	file, err := os.Open(userArgs.Network)
	if err != nil {
		fmt.Println("Error opening the network map file")
		os.Exit(1)
	}
	defer file.Close()

	var stations []string
	conns := make(map[string][]string)

	// boolean switch stations -> connections
	readStation := true

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if len(line) == 0 || line[0] == '#' || strings.HasPrefix(line, "stations:") {
			continue
		}

		if strings.HasPrefix(line, "connections:") {
			readStation = false
			continue
		}

		if readStation {
			cleanLine := strings.ReplaceAll(line, ",", " ,")
			parts := strings.Fields(strings.ToLower(cleanLine))
			if len(parts) > 0 {
				stations = append(stations, parts[0])
			}
		} else {
			cleanLine := strings.ReplaceAll(line, "-", " ")
			parts := strings.Fields(strings.ToLower(cleanLine))
			if len(parts) == 2 {
				from, to := parts[0], parts[1]

				conns[from] = append(conns[from], to)
				conns[to] = append(conns[to], from)
			}
		}
	}

	// test print stations and given connections
	fmt.Println(conns)
	fmt.Println(stations)
}
