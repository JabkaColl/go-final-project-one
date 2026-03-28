package scheduler

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)


func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	// Проверка на пустое правило
	if repeat == "" {
		return "", errors.New("empty repeat rule")
	}


	start, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %w", err)
	}


	parts := strings.Split(repeat, " ")
	if len(parts) == 0 {
		return "", errors.New("invalid repeat format")
	}

	switch parts[0] {
	case "d":
		return handleDaily(now, start, parts)
	case "y":
		return handleYearly(now, start), nil
	default:

		return "", errors.New("unsupported repeat format")
	}
}


func handleDaily(now time.Time, start time.Time, parts []string) (string, error) {

	if len(parts) < 2 {
		return "", errors.New("missing days interval for d rule")
	}


	interval, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", errors.New("invalid days interval")
	}


	if interval <= 0 || interval > 400 {
		return "", errors.New("days interval must be between 1 and 400")
	}

	date := start
	for {
		date = date.AddDate(0, 0, interval)
		if AfterNow(date, now) {
			break
		}
	}

	return date.Format("20060102"), nil
}

func handleYearly(now time.Time, start time.Time) string {
	date := start

	for {
		date = date.AddDate(1, 0, 0)
		if AfterNow(date, now) {
			break
		}
	}
	return date.Format("20060102")
}

func AfterNow(date, now time.Time) bool {

	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()

	if y1 > y2 {
		return true
	}
	if y1 < y2 {
		return false
	}
	if m1 > m2 {
		return true
	}
	if m1 < m2 {
		return false
	}
	return d1 > d2
}
