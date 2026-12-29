package main

import (
	"fmt"
	"time"
)

type TimerConfig struct {
	WorkDuration time.Duration
	ShortBreakDuration time.Duration
	LongBreakDuration time.Duration
	Cycles int
}

func mapToConfig(workHours int, workMinutes int, shortBreakMinutes int, longBreakMinutes int, cycles int) TimerConfig {
	workDuration := time.Duration(workHours) * time.Hour + time.Duration(workMinutes) * time.Minute
	shortBreakDuration := time.Duration(shortBreakMinutes) * time.Minute
	longBreakDuration := time.Duration(longBreakMinutes) * time.Minute

	fmt.Println("work duration", workDuration)
	fmt.Println("short break", shortBreakDuration)
	fmt.Println("long break", longBreakDuration)
	fmt.Println("Cycles ", cycles)

	return TimerConfig{
		WorkDuration: workDuration,
		ShortBreakDuration: shortBreakDuration,
		LongBreakDuration: longBreakDuration,
		Cycles: cycles,
	}
}