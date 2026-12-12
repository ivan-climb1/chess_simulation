package chess

import "math/rand/v2"

func randomBoardIndex() int {
	return rand.IntN(BoardSize)
}

func nextSquare(current Square) Square {
	target := current
	if needMoveByColumns() {
		target.Col = otherInRange(current.Col)
	} else {
		target.Row = otherInRange(current.Row)
	}

	return target
}

func needMoveByColumns() bool {
	return rand.IntN(2) == 0
}

func otherInRange(current int) int {
	candidate := randomBoardIndex()
	if candidate != current {
		return candidate
	}

	if current > 0 {
		return candidate - 1
	}

	return 1
}
