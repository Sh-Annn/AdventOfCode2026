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

func main() {
	body := ReadFile("input")

	colorTatal := caculateColorTotal(body)
	fmt.Printf("colorTotal:   ")
	PrintMap(colorTatal)

	activeColorNum := caculateActiveColors(colorTatal)
	fmt.Printf("activeColorNum: %d\n", activeColorNum)

	// 计算第一个颜色
	key := make([]rune, 0, len(body))
	for i := 0; i < len(body); i++ {
		key = append(key, rune(body[i]))
	}
	sort.SliceStable(key, func(i, j int) bool {
		return colorMap[key[i]] < colorMap[key[j]]
	})
	current := key[0]
	fmt.Printf("firstColor: %s\n", string(current))
	stepTotalv := 0

	// 初始颜色 * 出现次数
	// 查找下一个颜色和步长
	// 增加步长并将初始颜色改为下一个颜色

	// 怎么确定循环条件
	// 统计有次数的颜色总数

	for activeColorNum > 0 {
		stepTotalv += caculateSteps(colorTatal[current])
		colorTatal[current] = 0
		activeColorNum = caculateActiveColors(colorTatal)
		fmt.Printf("self stepTotalv: %d\n", stepTotalv)

		next, nextStep := caculateColorNext(colorTatal, current)
		stepTotalv += nextStep
		fmt.Printf("with next stepTotalv: %d\n", stepTotalv)

		current = next

		// 减去不同颜色的过渡的那一次
		colorTatal[current] -= 1

	}

	fmt.Println(stepTotalv)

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

func caculateActiveColors(colorTotal map[rune]int) int {
	var num int
	for _, v := range colorTotal {
		if v == 0 {
			continue
		}
		num++
	}
	return num
}

func caculateColorNext(colorRemain map[rune]int, current rune) (rune, int) {
	// colorRemain:
	// 'r': 10   'o': 9 ...

	// 计算当前颜色与其他颜色的距离, 最大值为 6，即自身
	var currentColorStep = make(map[rune]int)
	for k, _ := range colorRemain {
		// 非当前颜色，并且颜色次数为空
		if k == current || colorRemain[k] == 0 {
			continue
		}

		// 计算当前颜色与剩余颜色的距离
		step := caculateOneStep(colorMap[current], colorMap[k])
		currentColorStep[k] = step
	}

	fmt.Printf("currentColorStep: ")
	PrintMap(currentColorStep)

	//
	//for k := range colorRemain()
	var maxColor rune
	var maxColorStep int = 0
	for k, v := range currentColorStep {
		if k == current || colorRemain[k] == 0 {
			continue
		}
		if v > maxColorStep {
			maxColor = k
			maxColorStep = v
		}
	}

	fmt.Println(string(maxColor), maxColorStep)
	return maxColor, maxColorStep
}

func caculateSteps(colorCount int) int {
	return ColorNum * colorCount

}

func caculateOneStep(current, next int) int {
	var stepCount = 0
	if next > current {
		// r o y g b v
		//   C   N
		stepCount = next - current
	} else {
		// r o y g b v
		// N       C
		stepCount = 6 - (current - next)
	}
	return stepCount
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
