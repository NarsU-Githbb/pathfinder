package simulation

import "pathfinder/network"

type Move struct {
    TrainID int
    Station string
}

type Train struct {
    ID   int
    Path network.Path
    Pos  int
    Done bool
}
