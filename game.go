package main

import(
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	Board *Board
	Menu *Menu
}

func (g *Game) Load() {
	g.Board = NewBoard(9)
	g.Board.New()
	
	g.Menu = NewMenu()
	g.Menu.DiffExt = g.Board.Difficulty
	g.Menu.NewExt = g.Board.New
	g.Menu.ResetExt = g.Board.Reset
	g.Menu.CheckExt = g.Board.Check
}

func (g *Game) Update() error {
	g.Board.Update()
	g.Menu.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.Board.Draw(screen)
	g.Menu.Draw(screen)
}

//Utils
func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return GAMEWIDTH, GAMEHEIGHT
}