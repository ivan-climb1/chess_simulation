package chess

import (
	"math/rand/v2"
	"sync"
	"time"
)

type Board struct {
	mutex        sync.Mutex
	cond         *sync.Cond
	rand         *rand.Rand
	cells        [BoardSize * BoardSize]bool
	positions    map[int]Square
	blockedCells map[int]int
}

func NewBoard(rookCount int) *Board {
	board := &Board{
		rand:         rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
		positions:    make(map[int]Square, rookCount),
		blockedCells: make(map[int]int),
	}

	board.cond = sync.NewCond(&board.mutex)

	random := NewRandom()
	for id := 1; id <= rookCount; id++ {
		for {
			candidate := Square{random.BoardIndex(), random.BoardIndex()}
			if !board.cells[toIndex(candidate)] {
				board.cells[toIndex(candidate)] = true
				board.positions[id] = candidate
				break
			}
		}
	}

	return board
}

func (board *Board) GetPosition(rookId int) Square {
	board.mutex.Lock()
	defer board.mutex.Unlock()

	return board.positions[rookId]
}

func (board *Board) MoveRook(rookId int, target Square) bool {
	board.mutex.Lock()
	defer board.mutex.Unlock()

	from, ok := board.positions[rookId]
	if !ok {
		return false
	}

	deadline := time.Now().Add(MoveTimeout)

	for {
		pathFree, blockedCell := board.isPathFree(from, target)
		if pathFree {
			board.makeMove(from, target)
			board.positions[rookId] = target
			return true
		}

		blockedCellIndx := toIndex(blockedCell)
		board.blockedCells[blockedCellIndx]++

		unblocked := board.waitForUnblock(blockedCellIndx, deadline)
		if unblocked {
			continue
		}

	}

}

func (board *Board) isPathFree(from, to Square) (bool, Square) {
	rowStep := stepTowards(from.Row, to.Row)
	colStep := stepTowards(from.Col, to.Col)

	current := Square{Row: from.Row + rowStep, Col: from.Col + colStep}
	for {
		if board.cells[toIndex(current)] {
			return false, current
		}

		if current == to {
			break
		}

		current.Row += rowStep
		current.Col += colStep
	}

	return true, Square{}
}

func (board *Board) makeMove(from, to Square) {
	board.cells[toIndex(from)] = false
	board.cells[toIndex(to)] = true

	if _, isPresent := board.blockedCells[toIndex(from)]; isPresent {
		delete(board.blockedCells, toIndex(from))
		board.cond.Broadcast()
	}
}

func (board *Board) waitForUnblock(blockedCellIdx int, deadline time.Time) bool {
	timer := time.AfterFunc(time.Until(deadline), func() {
		board.mutex.Lock()
		board.cond.Broadcast()
		board.mutex.Unlock()
	})
	defer timer.Stop()

	for {
		board.cond.Wait()

		if time.Now().Before(deadline) {
			if _, isPrresent := board.blockedCells[blockedCellIdx]; isPrresent {
				continue
			}

			return true
		}

		return false
	}
}

func (board *Board) releaseCell(blockedCellIdx int) {
	_, isPresent := board.blockedCells[blockedCellIdx]
	if !isPresent {
		return
	}

	board.blockedCells[blockedCellIdx]--
	if board.blockedCells[blockedCellIdx] == 0 {
		delete(board.blockedCells, blockedCellIdx)
	}
}
