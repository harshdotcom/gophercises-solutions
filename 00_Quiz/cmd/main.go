package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
)

var count = 0

func takeText() {
	f, err := excelize.OpenFile("temp/Quiz.xlsx")
	errorLog(err)

	rows, err := f.GetRows("Sheet1")
	errorLog(err)

	count = 0 // FIX: use global variable

	for _, row := range rows {

		first := row[0]
		second := row[1]

		num, _ := strconv.Atoi(second)

		fmt.Println("Question:", first)

		var answer int
		fmt.Print("Enter Your Answer: ")
		fmt.Scan(&answer)

		if answer == num {
			count++
		}
	}

	fmt.Printf("Your Final Score (inside function): %v\n", count)
}

func main() {

	go takeText()
	time.Sleep(5 * time.Second)
	fmt.Printf("Total Score: %v\n", count)
}

func errorLog(err error) {
	if err != nil {
		fmt.Println(err)
	}
}
