# audio-bitrate

Small CLI tool written in Go to calculate the **average audio bitrate** of a media file using `ffprobe`.

## Prerequisites

- Go 1.25.5
- ffmpeg (with `ffprobe` available in PATH)
- Windows (should also work on Linux / macOS)

## Build

```
go build .
```

## Usage

```bash
audio_bitrate audio.aac
```
