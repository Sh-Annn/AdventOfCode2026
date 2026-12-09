package main

import (
	"fmt"
	"log"
	"os"
	"sort"
)

var ColorNum = 6
var colorMap = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func changeColorStep(from, to rune) int {
	if colorMap[from] < colorMap[to] {
		return colorMap[to] - colorMap[from]
	}
	return 6 - colorMap[from] + colorMap[to]
}

func main() {
	body := ReadFile("input")

	// colorTotal:
	// r:xxx o:xxx y:xxx ......
	colorTatal := caculateColorTotal(body)

	// 取出 colorTatal 中的 key
	colorStep := make(map[rune]int, len(colorTatal))
	var colors []rune
	for k, _ := range colorTatal {
		colors = append(colors, k)
		if colorMap[k] > colorMap['r'] {
			colorStep[k] = colorMap[k] - colorMap['r']
		} else {
			colorStep[k] = 6 - colorMap['r'] + colorMap[k]
		}
	}

	// 顺序始终正确，但是每次更改颜色需要再次计算一下步骤
	sort.Slice(colors, func(i, j int) bool {
		return colorStep[colors[i]] > colorStep[colors[j]]
	})

	result := 0
	// result2 += colorStep[colors[0]]
	// colorTatal[colors[0]] -= 1
	for i := 0; i < len(colorTatal); i++ {
		// 计算完一个颜色
		result += (colorTatal[colors[i]]) * 6
		// 更新步长
		if i+1 < len(colorTatal) {
			result += changeColorStep(colors[i], colors[i+1])
			colorTatal[colors[i+1]] -= 1
		}

	}
	fmt.Println(result)
}

func caculateColorTotal(body string) map[rune]int {
	colorTatal := make(map[rune]int)
	for _, v := range body {
		if _, ok := colorMap[v]; !ok {
			continue
		}
		colorTatal[v]++
	}
	return colorTatal
}

func ReadFile(filePath string) string {
	fileName := os.Args[1]

	// read file
	readBuf, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	return string(readBuf)
}

func PrintMap(colorTotal map[rune]int) {
	for k, v := range colorTotal {
		fmt.Printf("%s: %d  ", string(k), v)
	}
	fmt.Printf("\n")
}
