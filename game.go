package main

import (
	c "image/color"
	"time"
)

const (
	screenW = 625
	screenH = 625
	cellS   = 25
)

type Position struct {
	X, Y int
}
type Directions struct {
	X, Y int
}
type Game struct {
	snake         []Position
	startPosition Position
	tailSize      int8
	snakeColor    c.Color
	direction     Directions
	foodPosition  Position
	foodColor     c.Color
	lastMove      time.Time
	lastTurnTime  time.Time
	gameOver      bool
}

func (g *Game) ResetGame() {
	g.startPosition = Position{X: 10, Y: 10}
	g.snake = []Position{g.startPosition}
	g.direction = Directions{-1, 0}
	g.tailSize = 5
	g.gameOver = false
	g.GenerateFood()
}
