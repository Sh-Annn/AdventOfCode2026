package main

import (
	"fmt"
	"os"
)

type Grids struct {
	body  []rune
	width int
}

func (d Grids) isTreeIndex(x, y int) bool {
	if d.body[y*d.width+x] == '#' {
		return true
	}
	return false
}

func (d Grids) isInBox(x, y int) bool {
	return (x >= 0 && x < d.width) && (y >= 0 && y < d.width)
}

func (g Grids) getAllSquare() int {
	squareCount := 0
	for i := 0; i < len(g.body); i++ {
		x := i % g.width
		y := i / g.width

		// current index is not tree
		if !g.isTreeIndex(x, y) {
			continue
		}

		squareCount += g.caculateNextIndexs(x, y)
	}
	return squareCount
}

func (g Grids) caculateNextIndexs(x, y int) int {
	count := 0

	j := 1
	nextX := x + j
	nextY := y + j

	for g.isInBox(nextX, nextY) {
		if !g.isTreeIndex(nextX, nextY) {
			j += 1
			nextX = x + j
			nextY = y + j
			continue
		}
		if g.isTreeIndex(x, nextY) && g.isTreeIndex(nextX, y) {
			count += 1
		}
		j += 1
		nextX = x + j
		nextY = y + j
	}

	return count
}

func (d Grids) print() {
	for i := 0; i < len(d.body); i++ {
		fmt.Printf("%c", d.body[i])
		if (i+1)%d.width == 0 {
			fmt.Println()
		}
	}
}

// 将全部坐标存入 slice ，用来快速判断一个坐标是否为树
// 假设目前坐标在一棵树上，这棵树位于正方形左上角，判断一个正方形的步骤：
// 1. 获取正方形的右下角，直到该坐标是一棵树
// 2. 根据获取的右下角坐标，分别获取左下角和右上角，并判断是否为树
// 3. 更新左上角坐标，循环

// 需要注意：坐标越界
func main() {
	file := readFile("input")
	width := getWidthMax(file)

	grids := Grids{
		body:  []rune{},
		width: width,
	}
	transAllPointToBool(file, &grids)

	squareCount := grids.getAllSquare()

	fmt.Println(squareCount)
}

func readFile(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	return data
}

func getWidthMax(data []byte) int {
	widthMax := 0
	for i := range data {
		if data[i] == '\n' {
			break
		}

		widthMax += 1
	}
	return widthMax
}

// TODO: 过多的 append 可能导致性能浪费
func transAllPointToBool(data []byte, g *Grids) {
	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '#':
			g.body = append(g.body, '#')
		case '.':
			g.body = append(g.body, '.')
		case '\n':
			continue
		}
	}
}
