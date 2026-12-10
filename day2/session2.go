package main

import (
	"fmt"
	"log"
	"os"
	"sort"
)

var ColorNum = 6
var ColorOrder = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func changeColorStep(from, to rune) int {
	if ColorOrder[from] < ColorOrder[to] {
		return ColorOrder[to] - ColorOrder[from]
	}
	return 6 - ColorOrder[from] + ColorOrder[to]
}

func main() {
	body := ReadFile("input")

	// eachColorCount:
	// r:xxx o:xxx y:xxx ......
	eachColorCounts := caculateEeahColorCount(body)

	// 取出 eachColorCounts 中的 key
	eachColorDistance := make(map[rune]int, len(eachColorCounts))
	var colors []rune
	for k, _ := range eachColorCounts {
		colors = append(colors, k)
		if ColorOrder[k] > ColorOrder['r'] {
			eachColorDistance[k] = ColorOrder[k] - ColorOrder['r']
		} else {
			eachColorDistance[k] = 6 - ColorOrder['r'] + ColorOrder[k]
		}
	}

	// 顺序始终正确，但是每次更改颜色需要再次计算一下不同颜色的距离
	sort.Slice(colors, func(i, j int) bool {
		return eachColorDistance[colors[i]] > eachColorDistance[colors[j]]
	})

	result := 0
	for i := 0; i < len(eachColorCounts); i++ {
		// 计算完一个颜色
		result += (eachColorCounts[colors[i]]) * 6
		// 更改颜色的一次命令的距离
		if i+1 < len(eachColorCounts) {
			result += changeColorStep(colors[i], colors[i+1])
			eachColorCounts[colors[i+1]] -= 1
		}

	}
	fmt.Println(result)
}

func caculateEeahColorCount(body []byte) map[rune]int {
	eachColorCounts := make(map[rune]int)
	for _, v := range body {
		if _, ok := ColorOrder[rune(v)]; !ok {
			continue
		}
		eachColorCounts[rune(v)]++
	}
	return eachColorCounts
}

func ReadFile(filePath string) []byte {
	// read file
	readBuf, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	return readBuf
}

func PrintMap(eachColorCount map[rune]int) {
	for k, v := range eachColorCount {
		fmt.Printf("%s: %d  ", string(k), v)
	}
	fmt.Printf("\n")
}
