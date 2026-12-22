package main

import (
	"os"
	"time"
)

func main() {
	_ = os.WriteFile(`C:\Windows\Temp\lab_file_marker.txt`, []byte("LAB-FILE-MARKER "+time.Now().Format(time.RFC3339)), 0644)
}