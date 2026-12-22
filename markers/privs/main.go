package main

import (
	"os"
	"os/exec"
	"time"
)

func main() {
	out, err := exec.Command("whoami.exe", "/priv").CombinedOutput()
	result := "privilege marker at " + time.Now().Format(time.RFC3339) + "\r\n"
	result += "command output:\r\n" + string(out) + "\r\n"
	if err != nil {
		result += "error: " + err.Error() + "\r\n"
	}
	_ = os.WriteFile(`C:\Windows\Temp\whoami_priv.txt`, []byte(result), 0644)
}