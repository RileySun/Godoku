package main

import(
	//"log"
	"strconv"
	"strings"
	
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

//Create
type Box struct {
	x, y, w, h float32
	clickTimer, blinkTimer float64
	Data []*Cell
	activeCell int
	Board *Board
} //3x3 Grid

type Cell struct {
	Data int
	Locked bool
}

//Main
func (b *Box) Update() {
	b.Mouse()
	
	//Take input
	if b.Board.editing && b.activeCell != -1 {
		b.blinkTimer += 0.1
		if b.blinkTimer > 6 {
			b.blinkTimer = 0
		}
	
		//Get New Number
		var newNumber []ebiten.Key
		newNumber = inpututil.AppendJustReleasedKeys(newNumber[:0])
		
		//If nothing, return
		if len(newNumber) == 0 {
			return
		}
		
		//If is backspace
		if newNumber[0] == ebiten.KeyBackspace {
			b.Data[b.activeCell].Data = -1
			b.Board.editing = false
			b.activeCell = -1
			return
		}
		
		//Is Number
		if isNumberKey(newNumber[0]) {
			keyInt := b.GetNumber(newNumber[0].String())
			
			b.Data[b.activeCell].Data = keyInt
			b.Board.editing = false
			b.activeCell = -1
		}
	}
}

func (b *Box) Mouse() {
	b.clickTimer += 0.1
	if b.clickTimer > 1 && ebiten.IsMouseButtonPressed(0) {	
		iX, iY := ebiten.CursorPosition()
		x, y := float32(iX), float32(iY)
		
		selected := b.SelectCell(x, y)
		b.activeCell = selected
		if selected != -1 {
			b.blinkTimer = 0
			b.Board.editing = true
		}
		b.clickTimer = 0
	}
}

func (b *Box) Draw(screen *ebiten.Image) {
	//DEBUG
	vector.StrokeRect(screen, b.x, b.y, b.w, b.h, 2, GREEN, false)
	
	//Grid && Cell Contents
	var cX, cY float32 = b.x, b.y //Cell X, Cell Y
	var cW, cH float32 = b.w/3, b.h/3 //Cell W, Cell H
	cellCount := 0
	
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			//Grid Box
			vector.StrokeRect(screen, cX, cY, cW, cH, 2, RED, false)
			
			//Cell
			tOP := &text.DrawOptions{}
			cell := b.Data[cellCount]
			cellText := strconv.Itoa(cell.Data)
			
			//if is -1, show nothing
			if b.Data[cellCount].Data == -1 {
				cellText = " "
			}
			
			//Position
			tW, tH := getTextSize(cellText, NUMBER_FONT)
			textX := float64(cX) + (tW/2)
			textY := float64(cY) + (tH/2)
			tOP.GeoM.Translate(textX, textY)
			
			//Color
			if !cell.Locked {
				tOP.ColorScale.Scale(NRGBAtoFloat32(GOLD))
			}
			
			//Blink
			if b.activeCell == cellCount {
				if b.blinkTimer > 3 {
					cellText = "_"
					text.Draw(screen, cellText, NUMBER_FONT, tOP)
				} else {
					cellText = " "
				}
			} else {
				text.Draw(screen, cellText, NUMBER_FONT, tOP)
			}
			
			//Proceed
			cX += cW
			cellCount += 1
		}
		cX = b.x
		cY += cH
	}
	
	//Lines
	if b.x + b.w < float32(BOARDWIDTH) - 10 {
		vector.FillRect(screen, b.x + b.w - 2, b.y, 4, b.h, WHITE, false)
	} //Draw Right Line
	if b.y + b.h < float32(BOARDHEIGHT) - 10 {
		vector.FillRect(screen, b.x, b.y + b.h - 2, b.w, 4, WHITE, false)
	} //Draw Bottom Line
	
	//Cells
	//op := &text.DrawOptions{}
	//text.Draw(screen, b.Text, b.Font, op)
}

//Utils
func (b *Box) SelectCell(x, y float32) int {
	var cX, cY float32 = b.x, b.y //Cell X, Cell Y
	var cW, cH float32 = b.w/3, b.h/3 //Cell W, Cell H
	cellCount := 0
	
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if colCheck32(x - 1, y - 1, 3, 3,  cX, cY, cW, cH) {
				if !b.Data[cellCount].Locked {
					return cellCount
				} else {
					return -1
				}
			}
			cX += cW
			cellCount += 1
		}
		cX = b.x
		cY += cH
	}
	return -1
}

func (b *Box) SetData(newData []int) {
	b.Data = []*Cell{}
	
	for _, num := range newData {
		newCell := &Cell{Data:num, Locked:true}
		newCell.Locked = (num != -1)
		b.Data = append(b.Data, newCell)
	}
}

func (b *Box) GetData() []int {
	var output []int
	
	for _, cell := range b.Data {
		output = append(output, cell.Data)
	}
	
	return output
}

func (b *Box) GetNumber(numStr string) int {
	var intStr string
	if strings.Contains(numStr, "Digit") {
		intStr = numStr[5:]
	} else {
		intStr = numStr[6:]
	}
	
	keyInt, _ := strconv.Atoi(intStr)
	
	return keyInt
}