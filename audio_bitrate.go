package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	green = "\033[32m"
	reset = "\033[0m"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: audio_bitrate <file.aac>")
		os.Exit(1)
	}

	file := os.Args[1]

	cmd := exec.Command(
		"ffprobe",
		"-v", "error",
		"-show_entries", "format=duration,size",
		"-of", "default=noprint_wrappers=1",
		file,
	)

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Println("Error executing ffprobe:", err)
		os.Exit(1)
	}

	var duration float64
	var size int64

	for _, line := range strings.Split(out.String(), "\n") {
		line = strings.TrimSpace(line) // important for Windows

		if strings.HasPrefix(line, "duration=") {
			duration, _ = strconv.ParseFloat(
				strings.TrimPrefix(line, "duration="),
				64,
			)
		}

		if strings.HasPrefix(line, "size=") {
			size, _ = strconv.ParseInt(
				strings.TrimPrefix(line, "size="),
				10,
				64,
			)
		}
	}

	if duration <= 0 || size <= 0 {
		fmt.Println("Unable to read duration or size from ffprobe")
		os.Exit(1)
	}

	bitrate := float64(size*8) / duration / 1000 // kb/s

	fmt.Printf(
		"%sAverage bitrate: %.1f kb/s%s\n",
		green,
		bitrate,
		reset,
	)
}
