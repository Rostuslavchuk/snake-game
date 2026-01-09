package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	e_text "github.com/hajimehoshi/ebiten/v2/text"
	ebv "github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

func (g *Game) Update() error {
	eb.SetTPS(15)
	if g.gameOver {
		if eb.IsKeyPressed(eb.KeyEnter) {
			g.ResetGame()
		}
		return nil
	}

	keys := []eb.Key{
		eb.KeyArrowUp,
		eb.KeyArrowDown,
		eb.KeyArrowLeft,
		eb.KeyArrowRight,
	}
	for _, k := range keys {
		if eb.IsKeyPressed(k) {
			switch k {
			case eb.KeyArrowUp:
				if g.direction.Y != 1 {
					g.direction = Directions{0, -1}
				}
			case eb.KeyArrowDown:
				if g.direction.Y != -1 {
					g.direction = Directions{0, 1}
				}
			case eb.KeyArrowLeft:
				if g.direction.X != 1 {
					g.direction = Directions{-1, 0}
				}
			case eb.KeyArrowRight:
				if g.direction.X != -1 {
					g.direction = Directions{1, 0}
				}
			}
		}
	}

	g.startPosition.X += g.direction.X
	g.startPosition.Y += g.direction.Y

	x, y := g.startPosition.X, g.startPosition.Y
	if x < 0 {
		g.startPosition.X = cellS - 1
	}
	if x > cellS-1 {
		g.startPosition.X = 0
	}
	if y < 0 {
		g.startPosition.Y = cellS - 1
	}
	if y > cellS-1 {
		g.startPosition.Y = 0
	}

	intersect := false
	for _, cord := range g.snake {
		if g.startPosition.X == cord.X && g.startPosition.Y == cord.Y {
			intersect = true
		}
	}

	if intersect {
		g.gameOver = true
	}

	g.snake = append(g.snake, Position{X: g.startPosition.X, Y: g.startPosition.Y})

	for len(g.snake) > int(g.tailSize) {
		g.snake = g.snake[1:]
	}

	if g.startPosition.X == g.foodPosition.X && g.startPosition.Y == g.foodPosition.Y {
		g.tailSize++
		g.GenerateFood()
	}

	return nil
}

func (g *Game) Draw(screen *eb.Image) {
	screen.Clear()

	s := float32(cellS - 1)
	for _, cord := range g.snake {
		f_cord := GroupCord(cord)
		ebv.FillRect(screen, float32(f_cord.X), float32(f_cord.Y), float32(s), float32(s), g.snakeColor, true)
	}
	f_cord := GroupCord(g.foodPosition)
	ebv.FillRect(screen, float32(f_cord.X), float32(f_cord.Y), float32(s), float32(s), g.foodColor, true)

	msg := "Score: " + fmt.Sprint(g.tailSize-5)
	col := color.RGBA{255, 255, 255, 255}
	e_text.Draw(screen, msg, basicfont.Face7x13, 0, 10, col)

	if g.gameOver {
		screen.Clear()

		lines := []struct {
			msg string
			col color.Color
		}{
			{"GAME OVER", color.RGBA{255, 0, 0, 255}},
			{"Score: " + fmt.Sprint(g.tailSize-5), color.White},
			{"Press Enter to restart", color.White},
		}

		winW, winH := 200.0, 100.0
		winX := float32((screenW - int(winW)) / 2)
		winY := float32((screenH - int(winH)) / 2)
		lineHeight := 20

		for i, line := range lines {
			text.Draw(screen, line.msg, basicfont.Face7x13, int(winX), int(winY)+lineHeight*(i+1), line.col)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenW, screenH
}

func (g *Game) GenerateFood() {
	for {
		x := rand.Intn(cellS)
		y := rand.Intn(cellS)

		intersect := false
		for _, cord := range g.snake {
			if x == cord.X && y == cord.Y {
				intersect = true
			}
		}
		if !intersect {
			g.foodPosition = Position{X: x, Y: y}
			break
		}
	}
}

func GroupCord(cord Position) Position {
	return Position{X: cord.X * cellS, Y: cord.Y * cellS}
}

func main() {
	game := &Game{
		snake:         []Position{},
		startPosition: Position{X: cellS, Y: cellS},
		direction:     Directions{X: -1, Y: 0},
		tailSize:      5,
		gameOver:      false,
		snakeColor:    color.RGBA{R: 0, G: 255, B: 0, A: 255},
		foodColor:     color.RGBA{R: 255, G: 0, B: 0, A: 255},
	}

	game.GenerateFood()

	eb.SetWindowSize(screenW, screenH)
	eb.SetWindowTitle("Text")

	if err := eb.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
