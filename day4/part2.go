package main

import (
	"fmt"
	"os"
	"strings"
)

func getAppearColorCount(data []byte) int {
	result := make([]byte, 0, 1)
	resultCount := 0
	for i := 0; i < len(data); i++ {
		if data[i] != '?' && !strings.ContainsRune(string(result), rune(data[i])) {
			result = append(result, data[i])
			resultCount += 1
		}
	}

	// 如果切片中只有 ??? ，默认返回 1
	if resultCount == 0 {
		return 1
	}
	return resultCount
}

func main() {
	filePath := "input"
	data := ReadFile(filePath)

	//data := "o??v???y\n"
	//data := "rgbrgbrgbr\n"
	//	data := "???\n"

	trim := strings.Replace(string(data), "\n", "", -1)

	barcodes := []string{trim}
	fmt.Println("barcodes:", barcodes)

	// 依次尝试最短子序列长度
	// 让最短子序列重复至命令长度
	// 如果一个循环坐标能够只对应一个字母就完成
	total := 0
	for _, barcode := range barcodes {
		appearColorCount := getAppearColorCount([]byte(barcode))
		//fmt.Println("appearColorCount:", appearColorCount)

		// 需要的位数，默认从包含的字母开始
		bits := appearColorCount
		mp := make(map[int][]byte, 1)
	BarCode:
		for i := 0; i < bits; i++ {
			for j := 0; j < len(barcode); j++ {
				// 3个: ABC  i % bit  0:0  1:1 2:2 3:0
				mp[j%bits] = append(mp[j%bits], barcode[j])

			}
			//fmt.Println(mp)
			eq := false
			for k := 0; k < bits; k++ {
				count := getAppearColorCount(mp[k%bits])
				if count > 1 {
					clear(mp)
					bits++
					break
				}
			}
			if eq {
				break BarCode
			}
		}
		total += bits

	}
	fmt.Println("total:", total)
}

func ReadFile(filePath string) []byte {
	data, err := os.ReadFile(filePath)
	if err != nil {
		panic(fmt.Sprintf("Cannot Read File %s\n", filePath))
	}
	return data
}
