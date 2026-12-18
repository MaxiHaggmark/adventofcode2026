package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

type Coordinate struct {
	X int
	Y int
}

func calculateAllSquaresForACoordinate(baseCord Coordinate, treeMap map[Coordinate]bool) int {
	squareCount := 0
	sideLength := 0
	for cord := range treeMap {
		if baseCord.X-cord.X < 0 && baseCord.Y == cord.Y && treeMap[cord] == true {
			sideLength = abs(baseCord.X - cord.X)
			if treeMap[Coordinate{X: baseCord.X + sideLength, Y: baseCord.Y + sideLength}] == true &&
				treeMap[Coordinate{X: baseCord.X, Y: baseCord.Y + sideLength}] == true {
				squareCount++
			}
		}
	}
	return squareCount
}

func main() {
	testing := false
	fileContent, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer fileContent.Close()
	reader := bufio.NewReader(fileContent)
	coordinatesWithTrees := make(map[Coordinate]bool)
	counter := 0
	row := 0
	for {
		if c, _, err := reader.ReadRune(); err != nil {
			if err == io.EOF {
				break
			} else {
				log.Fatal(err)
			}
		} else {
			if c == '\n' {
				counter = 0
				row++
				continue
			}
			if c == '#' {
				coordinatesWithTrees[Coordinate{counter, row}] = true
			} else {
				coordinatesWithTrees[Coordinate{counter, row}] = false
			}
			counter++
		}
	}

	squareCount := 0
	for cord, tree := range coordinatesWithTrees {
		if tree {
			squareCount += calculateAllSquaresForACoordinate(cord, coordinatesWithTrees)
		}
	}

	fmt.Println(squareCount)

	//Optional test cases to see if map gets assigned as it should:
	if testing {
		testWaypointsAreCorrect(coordinatesWithTrees)
	}
}

func testWaypointsAreCorrect(testMap map[Coordinate]bool) {
	fmt.Println("Testing first line. Should be false true false")
	fmt.Println(testMap[Coordinate{23, 0}])
	fmt.Println(testMap[Coordinate{24, 0}]) //should be true!
	fmt.Println(testMap[Coordinate{25, 0}])

	fmt.Println("Testing second line. Should be false,true false")
	fmt.Println(testMap[Coordinate{22, 1}])
	fmt.Println(testMap[Coordinate{23, 1}]) // should be true!
	fmt.Println(testMap[Coordinate{24, 1}])
}
