package chess

import "time"

const (
	BoardSize   = 8
	TotalSteps  = 50
	MoveTimeout = 5 * time.Second
	SleepTime   = 300 * time.Millisecond
)

type Square struct {
	Row int
	Col int
}

func toIndex(square Square) int {
	return square.Row*BoardSize + square.Col
}

func stepTowards(from, to int) int {
	if to > from {
		return 1
	}

	if to < from {
		return -1
	}

	return 0
}
