package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

const (
	REFRESH_FREQUENCY  = 30
	START_REFRESH_HOUR = 7
	STOP_REFRESH_HOUR  = 0
)

func Print(output string, refreshFreq int) {
	refreshCountdown := secondsUntilRefresh(refreshFreq)
	for {
		clearScreen()
		fmt.Print(output)
		fmt.Printf("Refreshing in %ds...\n", refreshCountdown)
		if refreshCountdown <= 0 {
			break
		}
		time.Sleep(time.Second)
		refreshCountdown--
	}
}

// https://stackoverflow.com/questions/22891644/how-can-i-clear-the-terminal-screen-in-go
func clearScreen() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("clear")
	case "darwin":
		cmd = exec.Command("clear")
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

// TODO: Fix sleeping over night
func secondsUntilRefresh(refreshFreq int) int {
	now := time.Now()
	stopRefreshing := time.Date(
		now.Year(), now.Month(), now.Day(),
		STOP_REFRESH_HOUR, 0, 0, 0,
		now.Location())
	startRefreshing := time.Date(
		now.Year(), now.Month(), now.Day(),
		START_REFRESH_HOUR, 0, 0, 0,
		now.Location())

	if now.After(stopRefreshing) && now.Before(startRefreshing) {
		return int(startRefreshing.Sub(now).Seconds())
	} else {
		return refreshFreq
	}
}
