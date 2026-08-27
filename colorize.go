package main

import "strings"

const (
	LevelInfo = iota
	LevelWarn
	LevelError
	LevelDebug
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
)

func colorizeLine(line string) string {
	line = strings.ReplaceAll(line, "INFO", colorGreen+"INFO"+colorReset)
	line = strings.ReplaceAll(line, "WARN", colorYellow+"WARN"+colorReset)
	line = strings.ReplaceAll(line, "ERROR", colorRed+"ERROR"+colorReset)
	line = strings.ReplaceAll(line, "DEBUG", colorCyan+"DEBUG"+colorReset)
	return line
}
