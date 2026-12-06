package main

import (
	"log"
	"os"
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
	for i := 0; i < len(body); i++ {
		if body[i] == "" {
			continue
		}
		counts[body[i]]++
	}
	log.Println("count counts:", len(counts))

	// 将 map 中的 key 保存到一个 slice
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	log.Println("count key:", len(keys))

	// 如何找出 map 中出现次数最多的 3 个数
	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	log.Println(keys)

	// result
	var results []int
	for i := 0; i < 3; i++ {
		x, _ := strconv.Atoi(keys[i])
		results = append(results, x)
	}
	log.Println("results:", results)
	result := results[0] * results[1] * results[2]
	log.Println("result:", result)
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
