package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	green = "\033[32m"
	reset = "\033[0m"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: audio_bitrate <audio or video file>")
		os.Exit(1)
	}

	input := os.Args[1]
	tmpAudio := filepath.Base(input) + ".audio.tmp"

	// 1. Extract audio without re-encoding
	extract := exec.Command(
		"ffmpeg",
		"-y",
		"-i", input,
		"-map", "0:a:0",
		"-c", "copy",
		tmpAudio,
	)
	extract.Stderr = os.Stderr

	if err := extract.Run(); err != nil {
		fmt.Println("Error extracting audio:", err)
		os.Exit(1)
	}
	defer os.Remove(tmpAudio)

	// 2. Probe extracted audio
	cmd := exec.Command(
		"ffprobe",
		"-v", "error",
		"-show_entries", "format=duration,size",
		"-of", "default=noprint_wrappers=1",
		tmpAudio,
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
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "duration=") {
			duration, _ = strconv.ParseFloat(strings.TrimPrefix(line, "duration="), 64)
		}

		if strings.HasPrefix(line, "size=") {
			size, _ = strconv.ParseInt(strings.TrimPrefix(line, "size="), 10, 64)
		}
	}

	if duration <= 0 || size <= 0 {
		fmt.Println("Unable to determine audio duration or size")
		os.Exit(1)
	}

	bitrate := float64(size*8) / duration / 1000 // kb/s

	fmt.Printf(
		"%sAverage audio bitrate: %.1f kb/s%s\n",
		green,
		bitrate,
		reset,
	)
}
