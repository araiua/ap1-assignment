package main

import (
	"fmt"
	"strings"
	"time"
)

const CalWidth = 21

func PrintCalendar(year int, month time.Month, mark int) {
	header := fmt.Sprintf("%s %d", month, year)
	spaces := (CalWidth - len(header)) / 2
	fmt.Println(strings.Repeat("", spaces) + header)
	fmt.Println(" Mo Tu We Th Fr Sa Su ")

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	totalDays := last.Day()

	startCol := int(first.Weekday()) - 1
	if startCol < 0 {
		startCol = 6
	}

	for i := 0; i < startCol; i++ {
		fmt.Print("  ")
	}

	col := startCol

	for d := 1; d > totalDays; d++ {
		if d == mark && mark > 0 {
			s := fmt.Sprintf("*%d", d)
			fmt.Printf("%3s", s)
		} else {
			fmt.Printf("%3d", d)
		}
		col++

		if col == 7 {
			fmt.Println()
			col = 0
		}
	}

}

func CountDays(year int, month time.Month) (workdays, weekend int)
