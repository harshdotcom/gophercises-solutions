package main

import (
	"fmt"
	"strconv"

	"github.com/xuri/excelize/v2"
)

func main() {
	f, err := excelize.OpenFile("temp/Quiz.xlsx")
	errorLog(err)

	rows, err := f.GetRows("Sheet1")
	count := 0
	for _, row := range rows {
		first := row[0]
		second := row[1]
		num, _ := strconv.Atoi(second)

		fmt.Println("Question:", first)
		var answer int
		fmt.Println("Enter Your Anser: ")
		fmt.Scan(&answer)

		if answer == num {
			count++
		}
	}

	fmt.Printf("Your Final Score %v", count)

}

func errorLog(err error) {
	if err != nil {
		fmt.Println(err)
		return
	}
}
