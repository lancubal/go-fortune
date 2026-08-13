package main

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"strings"
)

// getFortunesDir asks the system fortune command for the fortunes directory location
func getFortunesDir() string {
	var out bytes.Buffer
	var stderr bytes.Buffer

	cmd := exec.Command("fortune", "-f")
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		log.Fatalf("error running fortune -f: %v, stderr: %s", err, stderr.String())
	}

	// Output format example: "100.00% /usr/share/fortune" or stderr in some distributions
	output := out.String()
	if output == "" {
		output = stderr.String()
	}

	lines := strings.Split(output, "\n")
	if len(lines) == 0 {
		log.Fatal("Could not determine fortune directory location")
	}

	// First line contains the directory path, e.g. "100,00% /usr/share/fortune"
	firstLine := lines[0]
	parts := strings.Fields(firstLine)
	if len(parts) < 2 {
		log.Fatalf("Unexpected output from fortune -f: %s", firstLine)
	}

	dirPath := parts[1]
	return dirPath
}

func main() {
	dir := getFortunesDir()
	fmt.Printf("Fortunes directory location: %s\n", dir)
}
