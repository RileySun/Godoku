package main

import(
	"log"
	
	"github.com/hajimehoshi/ebiten/v2"
	//"github.com/hajimehoshi/ebiten/v2/vector"
)

const BOARDWIDTH int = 480
const BOARDHEIGHT int = 480

type Board struct {
	size int
	editing bool
	Boxes []*Box
	Data, Peppered [][]int
	x, y float32
	difficulty string
}

//Main
func NewBoard(boardSize int) *Board {
	//Create
	board := &Board{
		size:9,
		difficulty:"EASY",
		editing:false,
		x:0, y:0,
	}
	
	return board
}

func (b *Board) Update() {
	for _, box := range b.Boxes {
		box.Update()
	}
}

func (b *Board) Draw(screen *ebiten.Image) {
	for _, b := range b.Boxes {
		b.Draw(screen)
	}
}

//Actions
func (b *Board) Clear() {
	b.Data = make([][]int, b.size)
	for i := 0; i < b.size; i++ {
    	b.Data[i] = make([]int, b.size)
	}
	
	b.Boxes = []*Box{}
} //Reset Board Data

func (b *Board) New() {
	b.Clear()
	_ = b.Fill()
	
	//Pepper
	b.Peppered = b.Pepper(b.Data)
	
	//Conver to to Box format
	boxData := b.Convert(b.Peppered)
	
	b.CreateBoxes(boxData)
} //Populate Board

func (b *Board) Fill() bool {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	var newRow []int
	
	for i:=0; i<9; i++ {
		for j:=0; j<9; j++ {
			if b.Data[i][j] == 0 {
				newRow = shuffleArray(numbers)
				for _, num := range newRow {
					if b.isValidFill(i, j, num) {
						b.Data[i][j] = num
						
						if b.Fill() {
							return true
						}
						
						b.Data[i][j] = 0
					}
				}
				return false
			}
		}
	}
	
	return true
} //Fill Board

func (b *Board) Convert(input [][]int) [][]int {
	var output [][]int
	var rowData []int
	
	rowStarts := []int{0, 3, 6}
	colStarts := []int{0, 3, 6}
	
	for _, rowS := range rowStarts {
		for _, colS := range colStarts {
			//Per Box
			for i:=0; i<3; i++ {
				for j:=0; j<3; j++ {
					rowData = append(rowData, input[rowS + i][colS + j])
				}
			}
			output = append(output, rowData)
			rowData = []int{}
		}
	}	
	
	return output

} //Convert to Box Format

func (b *Board) Pepper(rawData [][]int) [][]int {
	var toRemove int
	switch b.difficulty {
		case "EASY":
			toRemove = getRandomInt(30, 40)
		case "MEDIUM":
			toRemove = getRandomInt(47, 53)
		case "HARD":
			toRemove = getRandomInt(54, 59)
		case "EXTREME":
			toRemove = getRandomInt(60, 64)
	}
	
	newData := rawData
	for i:=0; i<toRemove; i++ {
		row := getRandomInt(0, 9)
		col := getRandomInt(0, 9)
		
		if !b.recursiveRemove(row, col, newData) {
			i--
		}
	}
	
	return rawData
} //Remove based of difficulty

func (b *Board) Reset() {
	b.Boxes = []*Box{}
	boxData := b.Convert(b.Peppered)
	b.CreateBoxes(boxData)
}

func (b *Board) Check() bool {
	var boxData [][]int
	for _, box := range b.Boxes {
		boxData = append(boxData, box.GetData())
	}
	convertData := b.Convert(boxData)

	for i, row := range convertData {
		for j, num := range row {	
			//Backtrack Algo
			if !b.isValidCheck(i, j, num, convertData) {
				return false
			}
		}
	}
	
	return true
} //Check Answer

func (b *Board) Difficulty() string {
	switch b.difficulty {
		case "EASY":
			b.difficulty = "MEDIUM"
		case "MEDIUM":
			b.difficulty = "HARD"
		case "HARD":
			b.difficulty = "EXTREME"
		case "EXTREME":
			b.difficulty = "EASY"
	}
	
	b.New() //Reset board to new difficulty
	
	return b.difficulty
} //Change difficulty of board

//Validate
func (b *Board) isValidFill(row, col, num int) bool {
	//If any missing, fail
	if num == -1 {
		return false
	}
	
	var rowCheck, colCheck, boxCheck bool = true, true, true
	
	//Row
	for _, data := range b.Data[row] {
		if data == num {
			rowCheck = false
		}
	}
	
	//Col
	colData := b.getColumn(b.Data, col)
	for _, data := range colData {
		if data == num {
			colCheck = false
		}
	}
	
	//Box
	rowStart := row - (row % 3)
	colStart := col - (col % 3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b.Data[rowStart + i][colStart + j] == num {
				boxCheck = false
			}
		}
	}
	
	return rowCheck && colCheck && boxCheck
}

func (b *Board) isValidCheck(row, col, num int, boxData [][]int) bool {
	//If any missing, fail
	if num == -1 {
		return false
	}
	
	//All must pass to be valid
	var rowCheck, colCheck, boxCheck bool = true, true, true
	
	//Row
	rowCount := 0
	for _, data := range boxData[row] {
		if data == num {
			rowCount++
		}
	}
	rowCheck = rowCount == 1
	
	//Col
	colCount := 0
	colData := b.getColumn(boxData, col)
	for _, data := range colData {
		if data == num {
			colCount++
		}
	}
	colCheck = colCount == 1
	
	//Box Check
	boxCount := 0
	rowStart := row - (row % 3)
	colStart := col - (col % 3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if boxData[rowStart + i][colStart + j] == num {
				boxCount++
			}
		}
	}
	boxCheck = boxCount == 1
	
	/*
	DEBUG
	if !rowCheck {
		log.Println("Row Check Failed: ", rowCount)
	}
	
	if !colCheck {
		log.Println("Col Check Failed: ", colCount)
	}
	
	if !boxCheck {
		log.Println("Row Check Failed: ", boxCount)
	}
	*/
	
	return rowCheck && colCheck && boxCheck
}

//Utils
func (b *Board) CreateBoxes(newData [][]int) {
	//Create Boxes
	boxDim := (BOARDWIDTH/b.size - 1) * 3
	boxW, boxH := float32(boxDim), float32(boxDim)
	
	xCount, yCount := BOARDWIDTH / int(boxDim), BOARDWIDTH / int(boxDim)
	
	var boxIndex = 0
	for r := 0; r < xCount; r++ {
		for c := 0; c < yCount; c++ {	
			newBox := &Box{
				x: float32(c) * boxW + 6,
				y: float32(r) * boxH + 6,
				w:boxW, h:boxH,
				activeCell:-1,
				clickTimer:0,
				Board:b,
			}
			newBox.SetData(newData[boxIndex])
			b.Boxes = append(b.Boxes, newBox)
			boxIndex++ 
		}	
	}
}

func (b *Board) getColumn(data [][]int, col int) []int {
	var colData []int
	for _, row := range data {
		colData = append(colData, row[col])
	}
	
	return colData
}

func (b *Board) Print(dataArr [][]int) {
	for _, row := range dataArr {
		log.Println(row)
	}
}

func (b *Board) recursiveRemove(row, col int, newData [][]int) bool {
	num := newData[row][col]
	
	if num != -1 {
		newData[row][col] = -1
		return true
	} else {
		return false
	}
}

/*
func (b *Board) rowCheck(row, num int) bool {
	for _, data := range b.Data[row] {
		if data == num {
			log.Println("Row Inspect: ", data, num)
			return false
		}
	}
	
	return true
}

func (b *Board) colCheck(col, num int) bool {
	colData := b.getColumn(col)
	
	for _, data := range colData {
		if data == num {
			return false
		}
	}
	
	return true
}

func (b *Board) boxCheck(row, col, num int) bool {
	rowStart := row - (row % 3)
	colStart := col - (col % 3)
	
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b.Data[rowStart + i][colStart + j] == num {
				return false
			}
		}
	}
	
	return true
}
*/