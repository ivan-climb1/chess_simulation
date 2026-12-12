package chess

type Rook struct {
	m_id     int
	m_random Random
	m_board  *Board
}

func NewRock(id int, board *Board) *Rook {
	return &Rook{
		m_id:     id,
		m_board:  board,
		m_random: *NewRandom(),
	}
}

func (rook *Rook) Run() {

}
