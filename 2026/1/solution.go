// https://adventofcode.com/2026/day/1
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"time"
)


// #####################  <UTILS> #####################

var isTest *bool = flag.Bool("test", false, "Read the test input")


func timeTrack(start time.Time, name string) {
    elapsed := time.Since(start)
    log.Printf("%s took %s", name, elapsed)
}


func getFileInput(inputFile string) (string, error) {
	rawData, err := os.ReadFile(inputFile)
	if err != nil {
		return "", err
	}

	return string(rawData), nil
}

// ##################### </UTILS> #####################

func parseData(rawString string) ([]string) {
	re := regexp.MustCompile(`\D+`)
	return re.Split(rawString, -1)
}


func partOne(dataString string) (result int, err error) {
	defer timeTrack(time.Now(), "part one")
	
	ids := parseData(dataString)
	result_ids := make([]string, 0, 3)
	for {
		next_round := make([]string, 0, len(ids))
		unique_ids := make([]string, 0, len(ids))
		duplicate := make(map[string]bool)
		unique_inserted := make(map[string]bool)

		for _, id := range ids {
			if !duplicate[id] {
				duplicate[id] = true
			} else {
				next_round = append(next_round, id)
				if !unique_inserted[id] {
					unique_ids = append(unique_ids, id)
					unique_inserted[id] = true
				}
			}
		}

		if len(unique_ids) == 3 {
			result_ids = unique_ids
			break
		}

		ids = next_round
	}

	result = 1
	for _, str_id := range result_ids {
		parsed_id, _ := strconv.Atoi(str_id)
		result *= parsed_id
	}

	return
}


func partTwo(dataString string) (result int, err error) {
	defer timeTrack(time.Now(), "part two")

	ids := parseData(dataString)
	counter := make(map[string]int)

	for _, id := range ids {
		counter[id] += 1
	}

	sortedCounts := make([][]string, len(counter))
	for id, count := range counter {
		sortedCounts[count-1] = append(sortedCounts[count-1], id)
	}

	result = 1
	idsMultiplied := 0
	for _, countIds := range sortedCounts {
		for _, id := range countIds {
			if idsMultiplied >= 3 { return }
			parsedId, _ := strconv.Atoi(id)
			result *= parsedId
			idsMultiplied++
		}
	}

	return
}


func main() {
	flag.Parse()
	
	var inputFile string
	if *isTest {
		inputFile = "input_test.txt"
		fmt.Println("Running 2026/1 solution on test input.")
	} else {
		inputFile = "input.txt"
		fmt.Println("Running 2026/1 solution on full input.")
	}

	data, err := getFileInput(inputFile)
	if err != nil {
		fmt.Printf("Error reading file:\n> %v", err)
		return
	}

	partOneSolution, err := partOne(data)
	if err != nil {
		fmt.Printf("Error solving part one:\n> %v\n", err)
		return
	}
	fmt.Printf("Part 1: %v\n", partOneSolution)

	partTwoSolution, err := partTwo(data)
	if err != nil {
		fmt.Printf("Error solving part two:\n> %v\n", err)
		return
	}

	fmt.Printf("Part 2: %v\n", partTwoSolution)
}
