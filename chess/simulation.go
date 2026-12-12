package chess

import "sync"

type Simulation struct {
	m_board *Board
	m_rooks []*Rook
}

func NewSimulation(rookCount int) *Simulation {
	board := NewBoard(rookCount)
	rooks := make([]*Rook, 0, rookCount)

	for id := 1; id <= rookCount; id++ {
		rooks = append(rooks, NewRook(id, board))
	}

	return &Simulation{
		m_board: board,
		m_rooks: rooks,
	}
}

func (simulation *Simulation) Start() {
	var waitGroup sync.WaitGroup
	for _, rook := range simulation.m_rooks {
		waitGroup.Add(1)
		go func(rook *Rook) {
			defer waitGroup.Done()
			rook.Run()
		}(rook)
	}
	waitGroup.Wait()
}
