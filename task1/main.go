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

	for d := 1; d <= totalDays; d++ {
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
	if col != 0 {
		fmt.Println()
	}
}

func CountDays(year int, month time.Month) (int, int) {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	totalDays := last.Day()

	workdays := 0
	weekend := 0

	for d := 1; d <= totalDays; d++ {
		day := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
		switch day.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}

	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	w1, we1 := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", w1, we1)

	w2, we2 := CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", w2, we2)
}
