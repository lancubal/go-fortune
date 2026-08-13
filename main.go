package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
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

	output := out.String()
	if output == "" {
		output = stderr.String()
	}

	lines := strings.Split(output, "\n")
	if len(lines) == 0 {
		log.Fatal("Could not determine fortune directory location")
	}

	firstLine := lines[0]
	parts := strings.Fields(firstLine)
	if len(parts) < 2 {
		log.Fatalf("Unexpected output from fortune -f: %s", firstLine)
	}

	return parts[1]
}

func main() {
	dir := getFortunesDir()

	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if filepath.Ext(path) == ".dat" {
			return nil
		}

		if strings.Contains(path, "/off/") || strings.HasSuffix(path, "/off") {
			return nil
		}

		files = append(files, path)
		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	if len(files) == 0 {
		log.Fatal("No fortune files found")
	}

	rand.Seed(time.Now().UnixNano())
	randomFile := files[rand.Intn(len(files))]

	content, err := ioutil.ReadFile(randomFile)
	if err != nil {
		log.Fatal(err)
	}

	fortunes := strings.Split(string(content), "\n%\n")
	if len(fortunes) == 0 {
		log.Fatal("No fortunes found in file")
	}

	randomFortune := strings.TrimSpace(fortunes[rand.Intn(len(fortunes))])
	fmt.Println(randomFortune)
}
