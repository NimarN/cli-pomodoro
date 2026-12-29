package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {

	// We can set the working interval in hours and minutes
	var workHours = flag.Int("work-hours", 0, "Hours for work cycle")
	var workMinutes = flag.Int("work-minutes", 25, "Minutes for work cycle")

	// we set the breaks in minutes - not hours
	var shortBreakMinutes = flag.Int("short-break-minutes", 5, "Short break duration in minutes")
	var longBreakMinutes = flag.Int("long-break-minutes", 25, "Long break duration in minutes")

	var cycles = flag.Int("cycles", 4, "Cycles in the current pomodoro interval")

	// parse the flags
	flag.Parse()

	// validate the flags
	if err := validate(*workHours, *workMinutes, *shortBreakMinutes, *longBreakMinutes, *cycles); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// map the input to a timer configuration
	timerConfig := mapToConfig(*workHours, *workMinutes, *shortBreakMinutes, *longBreakMinutes, *cycles)

	// run the timer
	runTimer(timerConfig.WorkDuration)
}

func validate(workHours, workMinutes, shortBreak, longBreak, cycles int) error {
	if workHours < 0 || workMinutes < 0 {
		return errors.New("working duration cannot be negative")
	}

	if workHours == 0 && workMinutes == 0 {
		return errors.New("working duration cannot be 0")
	}

	if shortBreak < 1 || longBreak < 1 {
		return errors.New("break duration cannot be less than 1 minute")
	}

	if cycles < 1 {
		return errors.New("cycles must be greater than 0")
	}

	return nil
}
