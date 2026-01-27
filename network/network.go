package network

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// INFO holds name and coordinates
type Station struct {
	Name string
	X    int
	Y    int
}

// INFO updated to map for fast lookup of station data
type Network struct {
	Stations map[string]*Station
	Conns    map[string][]string
}

func Load(filename string) (*Network, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open network file: %w", err)
	}
	defer file.Close()

	net := &Network{
		Stations: make(map[string]*Station),
		Conns:    make(map[string][]string),
	}
	



	//INFO treak used coordinates
	usedCoordinates := make(map[string]string)
	routes := make(map[string]bool)

	readStation := true
	stationsHeaderFound := false
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		

		//INFO changed to handle comments first
		if idx := strings.Index(line, "#"); idx != -1 {
			line = line[:idx]
		}

		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		//INFO check the headers
		lowerLine := strings.ToLower(line)

		if strings.HasPrefix(lowerLine, "stations:") {
			readStation = true
			stationsHeaderFound = true
			continue
		}
		if strings.HasPrefix(lowerLine, "connections:") {
			readStation = false
			continue
		}

	

		//INFO skipping empty lines
		if len(line) == 0 {
			continue
		}

		if readStation {
			//INFO parse station name, x, y
			parts := strings.Split(line, ",")
			if len(parts) != 3 {
				return nil, fmt.Errorf(" 'connections:' missing or invalid station format: %s", line)
			}
			name := strings.TrimSpace(strings.ToLower(parts[0]))
			xStr := strings.TrimSpace(parts[1])
			yStr := strings.TrimSpace(parts[2])

			//INFO validate name of station
			if name == "" {
				return nil, fmt.Errorf("empty station name")
			}
			if _, exists := net.Stations[name]; exists {
				return nil, fmt.Errorf("duplicated station name %s", name)
			}
			//INFO validade coordinates
			x, errX := strconv.Atoi(xStr)
			y, errY := strconv.Atoi(yStr)
			if errX != nil || errY != nil || x < 0 || y < 0 {
				return nil, fmt.Errorf("invalid coordinates for %s, must be positive integer", name)
			}
			//INFO validate doupple coordinates
			coorKey := fmt.Sprintf("%d, %d", x, y)
			if owner, exists := usedCoordinates[coorKey]; exists {
				return nil, fmt.Errorf("duplicate coordinates: %s and %s @ %s", owner, name, coorKey)
			}

			//INFO save station
			net.Stations[name] = &Station{
				Name: name,
				X:    x,
				Y:    y,
			}
			if len(net.Stations) > 10000 {
				return nil, fmt.Errorf("Max size of network map is 10k stations")
			}
			usedCoordinates[coorKey] = name

	

		} else {
			//INFO simple split
			parts := strings.Split(line, "-")

			
						

			var from, to string
			found := false

			//INFO if split valid
			if len(parts) == 2 {
				from = strings.TrimSpace(strings.ToLower(parts[0]))
				to = strings.TrimSpace(strings.ToLower(parts[1]))
				if _, ok1 := net.Stations[from]; ok1 {
					if _, ok2 := net.Stations[to]; ok2 {
						found = true
					}
				}
			}

			//INFO if simple split failed
			if !found {
				//INFO scan for real separator
				for i := 0; i < len(line); i++ {
					if line[i] == '-' {
						//INFO maual split
						candidateFrom := strings.TrimSpace(strings.ToLower(line[:i]))
						candidateTo := strings.TrimSpace(strings.ToLower(line[i+1:]))

						//INFO check if both parts are valid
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
			// INFO check that there are not duplicate connections
			routeKey := from + "-" + to
			if from > to {
				routeKey = to + "-" + from
			}
		
			if routes[routeKey] {
				//fmt.Fprintln(os.Stderr, "Error")
				return nil, fmt.Errorf("duplicate route between %s and %s", from, to)
			}

			routes[routeKey] = true

			//INFO append connection
			net.Conns[from] = append(net.Conns[from], to)
			net.Conns[to] = append(net.Conns[to], from)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
		//INFO shows error if stations: is missing
		if !stationsHeaderFound {
			return nil, fmt.Errorf("missing 'stations:' section")
		}
	
	

	//fmt.Println(net)
	return net, nil
}

// INFO helper for start and end validation
func (n *Network) HasStation(name string) bool {
	_, ok := n.Stations[name]
	return ok
}
