package main

import (
	"fmt"
	"os"
)

type Point struct {
	x, y int
}

type Grid struct {
	body  []rune
	trees []Point
	width int
}

func (d Grid) isTreeIndex(p Point) bool {
	if d.body[p.y*d.width+p.x] == '#' {
		return true
	}
	return false
}

func (d Grid) isInBox(p Point) bool {
	return (p.x >= 0 && p.x < d.width) && (p.y >= 0 && p.y < d.width)
}

func (g Grid) getAllSquare() int {
	squareCount := 0
	for i := 0; i < len(g.trees); i++ {
		squareCount += g.caculateNextIndexs(i)
	}
	return squareCount / 2
}

func (g Grid) caculateNextIndexs(treeIndex int) int {
	count := 0

	// 遍历剩余 tree 的坐标
	for i := treeIndex + 1; i < len(g.trees); i++ {
		// 假定当前两点是对角线，计算剩余两点
		// A      B
		// C      D
		A := g.trees[treeIndex]
		D := g.trees[i]

		dx := D.x - A.x
		dy := D.y - A.y

		B, C, err := g.caculateBC(A, D, -dy, dx)
		if err != nil {
			continue
		}

		if !g.isInBox(B) || !g.isInBox(C) {
			continue
		}

		if !g.isTreeIndex(B) || !g.isTreeIndex(C) {
			continue
		}
		count++
	}

	return count
}

func (g Grid) caculateBC(A, D Point, x, y int) (Point, Point, error) {
	// B C 的坐标不是整数
	if (A.x+D.x+x)%2 != 0 ||
		(A.x+D.x+y)%2 != 0 {
		return Point{}, Point{}, fmt.Errorf("not int point")
	}

	return Point{
			(A.x + D.x + x) / 2,
			(A.y + D.y + y) / 2,
		},

		Point{
			(A.x + D.x - x) / 2,
			(A.y + D.y - y) / 2,
		},
		nil
}

func (d Grid) print() {
	for i := 0; i < len(d.body); i++ {
		fmt.Printf("%c", d.body[i])
		if (i+1)%d.width == 0 {
			fmt.Println()
		}
	}
}

var testData = [][]byte{
	[]byte("..#..\n.....\n#...#\n.....\n..#..\n"),
	[]byte("#...#\n.....\n.....\n.....\n#...#\n"),
	[]byte("#####\n#####\n#####\n#####\n#####\n"),
	[]byte("#######\n#######\n#######\n#######\n#######\n#######\n#######\n"),
}

func main() {
	file := readFile("input")
	//file := testData[3]
	width := getWidthMax(file)

	grids := Grid{
		body:  []rune{},
		trees: []Point{},
		width: width,
	}
	transAllPoint(file, &grids)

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
func transAllPoint(data []byte, g *Grid) {
	x := 0
	y := 0

	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			continue
		}

		switch data[i] {
		case '#':
			g.body = append(g.body, '#')
			g.trees = append(g.trees, Point{x: x, y: y})
		case '.':
			g.body = append(g.body, '.')
		}

		x += 1
		if x%g.width == 0 {
			y += 1
			x = 0
		}
	}
}
