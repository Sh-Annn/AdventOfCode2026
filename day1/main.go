package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// 重构？将职责分离，清理main
// 有没有更好的解决办法？
func main() {
	if len(os.Args) < 2 {
		log.Fatalf("needs file path")
	}
	body := ReadFile(os.Args[1])
	//	log.Println("count body:", len(body))

	// count number
	counts := make(map[string]int)
	getCounts(counts, body)

	keys := getSortedKeys(counts)

	result := getResult(keys)

	fmt.Println(result)

}

func ReadFile(filePath string) []string {
	fileName := os.Args[1]

	// read file
	readBuf, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	// slipt file
	body := string(readBuf)
	bodySplit := strings.Split(body, "\n")

	return bodySplit
}

func getCounts(m map[string]int, body []string) {
	for i := 0; i < len(body); i++ {
		if body[i] == "" {
			continue
		}
		m[body[i]]++
	}
}

func getSortedKeys(m map[string]int) []string {
	// 将 map 中的 key 保存到一个 slice
	// keys := make([]string, 0, len(counts))
	// for key := range counts {
	// 	keys = append(keys, key)
	// }
	keys := slices.Collect(maps.Keys(m))

	// 如何找出 map 中出现次数最多的 3 个数
	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})

	return keys
}

func getResult(keys []string) int {
	// result
	var results []int
	for i := 0; i < 3; i++ {
		x, _ := strconv.Atoi(keys[i])
		results = append(results, x)
	}
	return results[0] * results[1] * results[2]
}
