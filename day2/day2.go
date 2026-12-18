package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
)

func getIndexFromPathing(a rune, pathing string) int {
	for pos, char := range pathing {
		if a == char {
			return pos + 1
		}
	}
	return 0
}

func sortWaypoints(a, b rune, pathing string, start rune, orderedMap map[rune]int) bool {
	for _, char := range pathing {
		if char == start {
			orderedMap[char] = len(pathing) + 1
		} else {
			orderedMap[char] = getIndexFromPathing(char, pathing)
		}
	}
	return orderedMap[a] > orderedMap[b]
}

func getCurrencyMap(waypoints []rune) map[rune]int {
	bank := make(map[rune]int)
	for _, char := range waypoints {
		if _, ok := bank[char]; ok {
			bank[char] = bank[char] + 1
		} else {
			bank[char] = 1
		}
	}
	return bank
}

func calculateDistance(a, b rune, pathing string) int {
	startRunePos := 0
	finalRunePos := 0
	length := len(pathing)

	for pos, char := range pathing {
		if a == char {
			startRunePos = pos + 1
		}
		if b == char {
			finalRunePos = pos + 1
		}
	}
	if startRunePos > finalRunePos {
		counter := 0
		for i := startRunePos + 1; i <= length; i++ {
			counter++
		}
		return counter + finalRunePos
	} else if finalRunePos > startRunePos {
		return finalRunePos - startRunePos
	} else {
		return length
	}
}

func main() {
	pathing := "roygbv"
	fileContent, err := os.Open("day2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer fileContent.Close()

	reader := bufio.NewReader(fileContent)
	counter := 0
	prevWp := 'r'
	wayPoints := []rune{}
	for {
		if c, sz, err := reader.ReadRune(); err != nil {
			if err == io.EOF {
				break
			} else {
				log.Fatal(err)
			}
		} else {
			_ = sz
			counter = counter + calculateDistance(prevWp, c, pathing)
			prevWp = c
			wayPoints = append(wayPoints, c)
		}
	}

	wayPoints = append(wayPoints, prevWp)
	bank := getCurrencyMap(wayPoints)
	copiedMap := make(map[rune]int)
	for key, value := range bank {
		copiedMap[key] = value
	}

	keys := make([]rune, 0, len(copiedMap))

	for k := range copiedMap {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return sortWaypoints(keys[i], keys[j], pathing, 'r', copiedMap)
	})

	maxCounter := 0

	for pos, k := range keys {
		for i := 0; i < bank[k]-1; i++ {
			maxCounter = maxCounter + 6
		}
		if pos != len(keys)-1 {
			maxCounter = maxCounter + calculateDistance(k, keys[pos+1], pathing)
		}
	}

	fmt.Println("Distance in order:", counter)
	fmt.Println("Max distance possible: ", maxCounter)
}
