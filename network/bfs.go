package network

type Pathfinder interface {
	Name() string
	FindPaths(
		net *Network,
		start string,
		end string,
	) []Path
}

// BFS implements Pathfinder using Breadth-First Search
type BFS struct{}

func (BFS) Name() string {
	return "BFS"
}

func (BFS) FindPaths(
	net *Network,
	start string,
	end string,
) []Path {

	path := FindPath(net, start, end)
	if path == nil {
		return nil
	}

	return []Path{path}
}


//INFO BFS, Breadth First Search

func FindPath(net *Network, start, end string) []string {
	queue := []string{start}
	visited := map[string]bool{start: true}
	cameFrom := make(map[string]string)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == end {
			break
		}

		for _, next := range net.Conns[current] {
			if !visited[next] {
				visited[next] = true
				cameFrom[next] = current
				queue = append(queue, next)
			}
		}
	}

	path := []string{}
	cur := end

	for {
		path = append([]string{cur}, path...)
		if cur == start {
			break
		}

		prev, ok := cameFrom[cur]
		if !ok {
			//INFO no path found
			return nil
		}
		cur = prev
	}
	return path
}
