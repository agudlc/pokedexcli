package main

import "math/rand"

func getChance(exp int) int {
	switch {
	case exp <= 60:
		return 90
	case exp <= 140:
		return 60
	case exp <= 340:
		return 30
	case exp > 340:
		return 10
	default:
		return 0
	}
}

func TryToGetIt(exp int) bool {
	possibility := rand.Intn(100)
	chance := getChance(exp)
	if possibility >= chance {
		return true
	}
	return false
}
