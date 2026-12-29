package main

import (
	"testing"
	"time"
)

func TestMapToConfig(t *testing.T) {
	tests := []struct {
		name                                                                string
		workHours, workMinutes, shortBreakMinutes, longBreakMinutes, cycles int
		want                                                                TimerConfig
	}{
		{
			name:              "Positive durations",
			workHours:         1,
			workMinutes:       30,
			shortBreakMinutes: 5,
			longBreakMinutes:  25,
			cycles:            4,
			want: TimerConfig{
				WorkDuration:       90 * time.Minute,
				ShortBreakDuration: 5 * time.Minute,
				LongBreakDuration:  25 * time.Minute,
				Cycles:             4,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapToConfig(tt.workHours, tt.workMinutes, tt.shortBreakMinutes, tt.longBreakMinutes, tt.cycles)
			if got != tt.want {
				t.Errorf("mapToconfig(%d, %d, %d, %d, %d) = %v, wanted: %v", tt.workHours, tt.workMinutes, tt.shortBreakMinutes, tt.longBreakMinutes, tt.cycles, got, tt.want)
			}
		})
	}

}
