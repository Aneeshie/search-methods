package model

type State struct {
	Jug1 int
	Jug2 int
	Path []State
}

func NewState(j1, j2 int, path []State) State {
	return State{
		Jug1: j1,
		Jug2: j2,
		Path: path,
	}
}
