package main

import (
	"fmt"
	"time"
)

const CalWidth = 21

func PrintCalendar(year int, month time.Month, mark int) {
	header := fmt.Sprintf("%s %d", month, year)
}

func CountDays(year int, month time.Month) (workdays, weekend int)
