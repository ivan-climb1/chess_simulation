package chess

import "time"

const (
	BoardSize   = 8
	TotalSteps  = 50
	MoveTimeout = 5 * time.Second
	SleepTime   = 300 * time.Millisecond
)
