package network

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Network struct {
	Stations []string
	Conns    map[string][]string
}

func Load(filename string) (*Network, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open network file: %w", err)
	}
	defer file.Close()

	net := &Network{
		Stations: []string{},
		Conns:    make(map[string][]string),
	}

	readStation := true
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		line = strings.TrimSpace(line)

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
				net.Stations = append(net.Stations, parts[0])
			}
		} else {
			cleanLine := strings.ReplaceAll(line, "-", " ")
			parts := strings.Fields(strings.ToLower(cleanLine))
			if len(parts) == 2 {
				from, to := parts[0], parts[1]

				net.Conns[from] = append(net.Conns[from], to)
				net.Conns[to] = append(net.Conns[to], from)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return net, nil
}

//INFO helper for start and end validation

func (n *Network) HasStation(name string) bool {
	for _, s := range n.Stations {
		if s == name {
			return true
		}
	}
	return false
}