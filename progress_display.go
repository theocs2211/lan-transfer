package main

import (
	"fmt"
	"strings"
)

type ProgressDisplay struct {
	started bool
}

func NewProgressDisplay() *ProgressDisplay {
	return &ProgressDisplay{}
}

func (pd *ProgressDisplay) DisplayProgreess(progress float64) {
	if progress >= 100 {
		progress = 100
		defer fmt.Println()
	}

	filled := int(progress / 100 * 20)

	if !pd.started {
		fmt.Print("[", strings.Repeat("=", max(0, filled-1)), ">", strings.Repeat(" ", 20-filled), "] ")
		fmt.Printf("%.1f%%", progress)
		pd.started = true
	} else {
		fmt.Print("\r\033[K[", strings.Repeat("=", max(0, filled-1)), ">", strings.Repeat(" ", 20-filled), "] ")
		fmt.Printf("%.1f%%", progress)
	}
}
