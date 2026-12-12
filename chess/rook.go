package chess

import (
	"fmt"
	"time"
)

type Rook struct {
	id     int
	random Random
	board  *Board
}

func NewRook(id int, board *Board) *Rook {
	return &Rook{
		id:     id,
		board:  board,
		random: NewRandom(),
	}
}

func (rook *Rook) Run() {
	step := 0
	for step < TotalSteps {
		current := rook.board.GetPosition(rook.id)
		target := rook.random.NextSquare(current)

		if rook.board.MoveRook(rook.id, target) {
			step++
			message := fmt.Sprintf("Rook %d move number %d -> (%d, %d)", rook.id, step, target.Row, target.Col)
			WriteLog(message)

			if step < TotalSteps {
				time.Sleep(SleepTime)
			}
		} else {
			message := fmt.Sprintf("Rook %d move number %d -> timeout", rook.id, step)
			WriteLog(message)
		}
	}

}
