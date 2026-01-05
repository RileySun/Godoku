package main

import(	
	//"log"
	"image/color"
	
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Menu struct {
	x, y float64
	clickTimer float64
	
	Difficulty, New, Reset, Check *TextButton
	Result color.NRGBA
	
	DiffExt func() string //External
	NewExt func() //External
	ResetExt func() //External
	CheckExt func() bool //External
}

//Main
func NewMenu() *Menu {
	menu := &Menu{
		clickTimer:0,
		Result:TRANSPARENT,
	}
	
	menu.Difficulty = NewTextButton("EASY", 15, 495, menu.ChangeDifficulty)
	menu.New = NewTextButton("NEW", 170, 495, menu.NewBoard)
	menu.Reset = NewTextButton("RESET", 255, 495, menu.ResetBoard)
	menu.Check = NewTextButton("CHECK", 370, 495, menu.CheckBoard)
	
	//Diff Button Init
	menu.Difficulty.Color = GREEN
	menu.Difficulty.x = 5 + (154-menu.Difficulty.w)/2
	
	return menu
}

func (m *Menu) Update() {
	m.Mouse()
}

func (m *Menu) Mouse() {
	m.clickTimer += 0.1
	if m.clickTimer > 1 && ebiten.IsMouseButtonPressed(0) {
		//Mouse Input
		iX, iY := ebiten.CursorPosition()
		x0, y0, w0, h0 := float64(iX) - 1, float64(iY) - 1, 3.0, 3.0
		m.clickTimer = 0
		
		var buttons = []*TextButton{m.Difficulty, m.New, m.Reset, m.Check}
		
		for _, b := range buttons {
			if colCheck64(x0, y0, w0, h0,  b.x, b.y, b.w, b.h) {
				b.onPress()
			}
		}
	}
}

func (m *Menu) Draw(screen *ebiten.Image) {
	//Win condition
	vector.FillRect(screen, 365, 485, 100, 35, m.Result, false)
	
	//Buttons
	m.Difficulty.Draw(screen)
	m.New.Draw(screen)
	m.Reset.Draw(screen)
	m.Check.Draw(screen)
}

//Actions
func (m *Menu) ChangeDifficulty() {
	m.Result = TRANSPARENT
	
	newDiff := m.DiffExt()
	
	//Update Button
	m.Difficulty.Text = newDiff
	m.Difficulty.w, m.Difficulty.h = text.Measure(newDiff, m.Difficulty.Font, m.Difficulty.Font.Size)
	
	//Update Position
	m.Difficulty.x = 5 + (154-m.Difficulty.w)/2
	
	//Swap Color
	switch m.Difficulty.Text {
		case "EASY":
			m.Difficulty.Color = GREEN
		case "MEDIUM":
			m.Difficulty.Color = GOLD
		case "HARD":
			m.Difficulty.Color = RED
		case "EXTREME":
			m.Difficulty.Color = PINK
	}	
}

func (m *Menu) NewBoard() {
	m.Result = TRANSPARENT
	m.NewExt()
}

func (m *Menu) ResetBoard() {
	m.Result = TRANSPARENT
	m.ResetExt() 
}

func (m *Menu) CheckBoard() {
	if m.CheckExt() {
		m.Result = GREEN
	} else {
		m.Result = RED
	}
}

//Text Button
type TextButton struct {
	x, y, w, h float64
	Text string
	Active bool
	Color color.NRGBA
	
	Font *text.GoTextFace
	onPress func()
}

func NewTextButton(buttonText string, x float64, y float64, onPress func()) *TextButton {
	button := &TextButton {
		x:x, y:y, Text:buttonText,
		Active:true,
		onPress:onPress,
		Font:MENU_FONT,
		Color:WHITE,
	}
	
	button.w, button.h = text.Measure(buttonText, button.Font, button.Font.Size)
	
	return button
}

func (b *TextButton) Draw(screen *ebiten.Image) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(b.x, b.y)
	op.LineSpacing = b.Font.Size
	op.ColorScale.Scale(NRGBAtoFloat32(b.Color))
	text.Draw(screen, b.Text, b.Font, op)
}