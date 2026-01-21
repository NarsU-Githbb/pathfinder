package network

type Path []string

type Pathfinder interface {
	Name() string
	FindPaths(
		net *Network,
		start string,
		end string,
	) []Path
}

func (n *Network) Neighbors(station string) []string {
	return n.Conns[station]
}
