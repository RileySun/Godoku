package main

import(
	"log"
	"time"
	"bytes"
	"math/rand"
	"image/color"
	
	_ "embed"
	
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//DESC DATA
const GAMEID = "com.sunshine.godoku"

//Colors
var RED color.NRGBA = color.NRGBA{R: 201, G: 27, B: 0, A: 255}
var GOLD color.NRGBA = color.NRGBA{R: 255, G: 199, B: 0, A: 255}
var GREEN color.NRGBA = color.NRGBA{R: 0, G: 194, B: 0, A: 255}
var PINK color.NRGBA = color.NRGBA{R: 255, G: 64, B: 255, A: 255}
var WHITE color.NRGBA = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
var TRANSPARENT color.NRGBA = color.NRGBA{R: 0, G: 0, B: 0, A: 0}

func NRGBAtoFloat32(newColor color.NRGBA) (float32, float32, float32, float32) {
	r := (float32(newColor.R) + 0.5)/256
	g := (float32(newColor.G) + 0.5)/256
	b := (float32(newColor.B) + 0.5)/256
	a := float32(1)
	return r, g, b, a
}

//Font
//go:embed Font.otf
var fontOTF []byte
var FACE *text.GoTextFaceSource
var NUMBER_FONT, MENU_FONT *text.GoTextFace
func loadFont(size float64) *text.GoTextFace {
	var err error
	FACE, err = text.NewGoTextFaceSource(bytes.NewReader(fontOTF))
	if err != nil {
		log.Fatal(err)
	}
	
	face := &text.GoTextFace{
		Source: FACE,
		Size:size,
	}
	
	return face
}
func getTextSize(newText string, font *text.GoTextFace) (float64, float64) {
	return text.Measure(newText, font, 10)
}

//Collision
func colCheck32(x1, y1, w1, h1,  x2, y2, w2, h2 float32) bool {
	return	x1 < x2+w2 &&
			x2 < x1+w1 &&
			y1 < y2+h2 &&
			y2 < y1+h1
} //For Board
func colCheck64(x1, y1, w1, h1,  x2, y2, w2, h2 float64) bool {
	return	x1 < x2+w2 &&
			x2 < x1+w1 &&
			y1 < y2+h2 &&
			y2 < y1+h1
} //For Buttons

//Keys
func isNumberKey(newKey ebiten.Key) bool {
	return newKey == ebiten.KeyDigit1 || newKey == ebiten.KeyDigit2 || newKey == ebiten.KeyDigit3 || newKey == ebiten.KeyDigit4 || newKey == ebiten.KeyDigit5 || newKey == ebiten.KeyDigit6 || newKey == ebiten.KeyDigit7 || newKey == ebiten.KeyDigit8 || newKey == ebiten.KeyDigit9|| newKey == ebiten.KeyNumpad1 || newKey == ebiten.KeyNumpad2 || newKey == ebiten.KeyNumpad3 || newKey == ebiten.KeyNumpad4 || newKey == ebiten.KeyNumpad5 || newKey == ebiten.KeyNumpad6 || newKey == ebiten.KeyNumpad7 || newKey == ebiten.KeyNumpad8 || newKey == ebiten.KeyNumpad9
}

//Math
func getRandomInt(min int, max int) int {
    return min + rand.Intn(max-min)
} //Excludes max so max+1
func shuffleArray(arr []int) []int {
	newArr := arr
	
	for i := range newArr {
    	j := rand.Intn(i + 1)
    	newArr[i], newArr[j] = newArr[j], newArr[i]
	}
    
    return newArr
}

//Init
func init() {
	NUMBER_FONT = loadFont(28)
	MENU_FONT = loadFont(18)
	
	rand.Seed(time.Now().UnixNano())
}
