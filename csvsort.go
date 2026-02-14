package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	// check if the path is provided as an argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <csv_file>")
		panic("path to csv file required")
	}

	filepath := os.Args[1]

	//open the file

	file, err := os.Open(filepath)

	if err != nil {
		panic("can not open the file: " + err.Error())
	}
	defer file.Close()

	//create a CSV reader

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1. //Don’t enforce equal number of fields. Allow variable columns.

	//read all the records from the CSV file
	records, err := reader.ReadAll()
	if err != nil {
		panic("can not read the file: " + err.Error())
	}

	var numbers []int

	for _, row := range records {
		for _, value := range row {
			// convert string to int
			num, err := strconv.Atoi(value)
			if err != nil {
				panic("can not convert to int: " + err.Error())
			}
			numbers = append(numbers, num)
		}
	}

	sort.Ints(numbers)
	fmt.Println("sorted numbers:")
	for _, num := range numbers {
		fmt.Println(num)
	}

}
