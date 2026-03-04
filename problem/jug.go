package problem

import "search-problems/model"

const Jug1Limit = 4
const Jug2Limit = 3
const Goal = 2

func IsGoalState(s model.State) bool {
	return s.Jug1 == Goal || s.Jug2 == Goal
}

func GetNewStates(s model.State) []model.State {

	newState := []model.State{}

	j1 := s.Jug1
	j2 := s.Jug2

	path := append(s.Path, s)

	// fill jug 1
	newState = append(newState, model.NewState(Jug1Limit, j2, path))

	//fill jug 2
	newState = append(newState, model.NewState(j1, Jug2Limit, path))

	//empty jug 1
	newState = append(newState, model.NewState(0, j2, path))

	// empty jug 2
	newState = append(newState, model.NewState(j1, 0, path))

	// jug1 -> jug2
	jug1ToJug2 := min(j1, Jug2Limit-j2)
	newState = append(newState, model.NewState(j1-jug1ToJug2, j2+jug1ToJug2, path))

	// jug2 -> jug1
	jug2ToJug1 := min(j2, Jug1Limit-j1)
	newState = append(newState, model.NewState(j1+jug2ToJug1, j2-jug2ToJug1, path))

	return newState
}
