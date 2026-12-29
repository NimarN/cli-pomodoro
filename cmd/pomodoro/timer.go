package main

import (
	"fmt"
	"math"
	"time"
)

type TimerConfig struct {
	WorkDuration       time.Duration
	ShortBreakDuration time.Duration
	LongBreakDuration  time.Duration
	Cycles             int
}

func mapToConfig(workHours int, workMinutes int, shortBreakMinutes int, longBreakMinutes int, cycles int) TimerConfig {
	workDuration := time.Duration(workHours)*time.Hour + time.Duration(workMinutes)*time.Minute
	shortBreakDuration := time.Duration(shortBreakMinutes) * time.Minute
	longBreakDuration := time.Duration(longBreakMinutes) * time.Minute

	return TimerConfig{
		WorkDuration:       workDuration,
		ShortBreakDuration: shortBreakDuration,
		LongBreakDuration:  longBreakDuration,
		Cycles:             cycles,
	}
}

func runTimer(timerDuration time.Duration) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	endTime := time.Now().Add(timerDuration)

	for {
		select {
		case <-ticker.C:
			remaining := time.Until(endTime)
			if remaining <= 0 {
				fmt.Println("Current Work Interval completed")
				return
			}

			total := int(math.Ceil(remaining.Seconds()))
			hours := total / 3600
			minutes := (total % 3600) / 60
			seconds := total % 60
			fmt.Printf("\r%02d:%02d:%02d", hours, minutes, seconds)

		}

	}
}
