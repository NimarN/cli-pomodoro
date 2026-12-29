package main

import (
	"flag"
)

func main() {

	// We can set the working interval in hours and minutes
	var workHours = flag.Int("work-hours", 0, "Hours for work cycle")
	var workMinutes = flag.Int("work-minutes", 25, "Minutes for work cycle")

	// we set the breaks in minutes - not hours
	var shortBreakMinutes = flag.Int("short-break-minutes", 5, "Short break duration in minutes")
	var longBreakMinutes = flag.Int("long-break-minutes", 25, "Long break duration in minutes")

	var cycles = flag.Int("cycles", 4, "Cycles Xin the current pomodoro")

	flag.Parse()
	
	mapToConfig(*workHours, *workMinutes, *shortBreakMinutes, *longBreakMinutes, *cycles)

}

