package main

import(
	"log"
	
	"github.com/hajimehoshi/ebiten/v2"
)

const GAMEWIDTH int = 480
const GAMEHEIGHT int = 540

func main() {
	ebiten.SetWindowSize(GAMEWIDTH, GAMEHEIGHT)
	ebiten.SetWindowTitle("Godoku")
	ebiten.SetWindowResizable(true)
	game := &Game{}
	
	game.Load()
	
	err := ebiten.RunGame(game)
	if err != nil {
		log.Println("TOP: ", err)
	}
}