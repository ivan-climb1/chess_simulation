package main

import (
	"chess_simulation/chess"
	"fmt"
)

func main() {
	const rookCount = 4

	fmt.Println("chess game")

	simulation := chess.NewSimulation(rookCount)
	simulation.Start()
}
