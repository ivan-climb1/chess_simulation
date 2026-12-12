package chess

import "math/rand/v2"

type Random struct {
	rand *rand.Rand
}

func NewRandom() *Random {
	return &Random{
		rand: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
}

func (random *Random) BoardIndex() int {
	return random.rand.IntN(BoardSize)
}

func (random *Random) NextSquare(current Square) Square {
	target := current
	if random.needMoveByColumns() {
		target.Col = random.otherInRange(current.Col)
	} else {
		target.Row = random.otherInRange(current.Row)
	}

	return target
}

func (random *Random) needMoveByColumns() bool {
	return random.rand.IntN(2) == 0
}

func (random *Random) otherInRange(current int) int {
	candidate := random.BoardIndex()
	if candidate != current {
		return candidate
	}

	if current > 0 {
		return candidate - 1
	}

	return 1
}
