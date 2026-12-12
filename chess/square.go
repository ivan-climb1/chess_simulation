package chess

type Square struct {
	Row int
	Col int
}

func toIndex(square Square) int {
	return square.Row*BoardSize + square.Col
}
