package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("Empty repeat")
	}
	ruleRepeat := strings.Split(repeat, " ")
	if len(ruleRepeat) > 2 || len(ruleRepeat) == 0 {
		return "", fmt.Errorf("Expecting 1 or 2 arguments, received %d", len(ruleRepeat))
	}
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}
	switch ruleRepeat[0] {
	case "d":
		if len(ruleRepeat) < 2 {
			return "", errors.New("Expecting 2 arguments, received 1")
		}
		interval, err := strconv.Atoi(ruleRepeat[1])
		if err != nil {
			return "", err
		}
		if interval > 400 || interval <= 0 {
			return "", fmt.Errorf("Max d 400")
		}
		if !date.Before(now) {
			date = date.AddDate(0, 0, interval)
			return date.Format(dateFormat), nil
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	default:
		return "", errors.New("Expecting d num or y")
	}
	return date.Format(dateFormat), nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}
