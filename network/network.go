package network

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Station holds name and coordinates
type Station struct {
	Name string
	X    int
	Y    int
}

// Network holds stations and connections
type Network struct {
	Stations map[string]*Station
	Conns    map[string][]string
}

// LoadNetwork loads a network from a file after checking for required sections
func Load(filename string) (*Network, error) {
	// Step 0: pre-check for sections
	if err := checkSections(filename); err != nil {
		return nil, err
	}

	// Step 1: open file for parsing
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open network file: %w", err)
	}
	defer file.Close()

	net := &Network{
		Stations: make(map[string]*Station),
		Conns:    make(map[string][]string),
	}

	usedCoordinates := make(map[string]string)
	routes := make(map[string]bool)

	readStations := false
	readConnections := false

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Remove comments
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		lowerLine := strings.ToLower(line)

		// Section headers
		if strings.HasPrefix(lowerLine, "stations:") {
			readStations = true
			readConnections = false
			continue
		} else if strings.HasPrefix(lowerLine, "connections:") {
			readStations = false
			readConnections = true
			continue
		}

		// Parse stations
		if readStations {
			parts := strings.Split(line, ",")
			if len(parts) != 3 {
				return nil, fmt.Errorf("invalid station format: %s", line)
			}

			name := strings.TrimSpace(strings.ToLower(parts[0]))
			xStr := strings.TrimSpace(parts[1])
			yStr := strings.TrimSpace(parts[2])

			if name == "" {
				return nil, fmt.Errorf("empty station name")
			}
			if _, exists := net.Stations[name]; exists {
				return nil, fmt.Errorf("duplicate station name: %s", name)
			}

			x, errX := strconv.Atoi(xStr)
			y, errY := strconv.Atoi(yStr)
			if errX != nil || errY != nil || x < 0 || y < 0 {
				return nil, fmt.Errorf("invalid coordinates for %s, must be positive integers", name)
			}

			coorKey := fmt.Sprintf("%d,%d", x, y)
			if owner, exists := usedCoordinates[coorKey]; exists {
				return nil, fmt.Errorf("duplicate coordinates: %s and %s at %s", owner, name, coorKey)
			}

			net.Stations[name] = &Station{
				Name: name,
				X:    x,
				Y:    y,
			}
			usedCoordinates[coorKey] = name

			if len(net.Stations) > 10000 {
				return nil, fmt.Errorf("max size of network is 10k stations")
			}

			continue
		}

		// Parse connections
		if readConnections {
			parts := strings.Split(line, "-")
			var from, to string
			found := false

			if len(parts) == 2 {
				from = strings.TrimSpace(strings.ToLower(parts[0]))
				to = strings.TrimSpace(strings.ToLower(parts[1]))
				if _, ok1 := net.Stations[from]; ok1 {
					if _, ok2 := net.Stations[to]; ok2 {
						found = true
					}
				}
			}

			if !found {
				for i := 0; i < len(line); i++ {
					if line[i] == '-' {
						candidateFrom := strings.TrimSpace(strings.ToLower(line[:i]))
						candidateTo := strings.TrimSpace(strings.ToLower(line[i+1:]))

						_, ok1 := net.Stations[candidateFrom]
						_, ok2 := net.Stations[candidateTo]

						if ok1 && ok2 {
							from = candidateFrom
							to = candidateTo
							found = true
							break
						}
					}
				}
			}

			if !found {
				return nil, fmt.Errorf("invalid connection format or unknown station: %s", line)
			}

			if from == to {
				return nil, fmt.Errorf("station connected to itself: %s", from)
			}

			routeKey := from + "-" + to
			if from > to {
				routeKey = to + "-" + from
			}
			if routes[routeKey] {
				return nil, fmt.Errorf("duplicate route between %s and %s", from, to)
			}
			routes[routeKey] = true

			net.Conns[from] = append(net.Conns[from], to)
			net.Conns[to] = append(net.Conns[to], from)

			continue
		}

		// Line outside any section
		return nil, fmt.Errorf("line outside of section: %s", line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Extra safety, though pre-check should catch this
	if len(net.Stations) == 0 {
		return nil, fmt.Errorf("no stations defined")
	}
	if len(net.Conns) == 0 {
		return nil, fmt.Errorf("no connections defined")
	}

	return net, nil
}

// checkSections ensures the file contains both stations and connections sections
func checkSections(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	foundStations := false
	foundConnections := false

	for scanner.Scan() {
		line := scanner.Text()
		// Remove comments
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)

		if strings.HasPrefix(lower, "stations:") {
			foundStations = true
		} else if strings.HasPrefix(lower, "connections:") {
			foundConnections = true
		}

		if foundStations && foundConnections {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	if !foundStations {
		return fmt.Errorf("file missing 'stations:' section")
	}
	if !foundConnections {
		return fmt.Errorf("file missing 'connections:' section")
	}

	return nil
}

// HasStation checks if a station exists
func (n *Network) HasStation(name string) bool {
	_, ok := n.Stations[name]
	return ok
}