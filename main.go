package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

var sleepTs time.Duration = 6

func main() {
	outputFile := "wifi.log"
	for {
		f, ferr := os.OpenFile(outputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if ferr != nil {
			fmt.Println("打开文件失败:", ferr)
			time.Sleep(3 * time.Second)
			continue
		}
		if b, _ := os.ReadFile(".stop"); len(b) > 0 {
			if string(b) == "stop" {
				f.WriteString("stoped!\n")
				f.Close()
				return
			}
		}

		now := time.Now()
		wifiStatus := checkWifiStatus()
		openWIFI := ""
		if wifiOFF := strings.Contains(wifiStatus, "Off"); wifiOFF {
			// if m := now.Minute(); m != 50 && m != 59 {
			// time.Sleep(time.Second * 10)
			// continue
			// }

			openWifi()
			openWIFI = "======== open WIFI " + now.Format("2006-01-02 15:04:05") + " ========\n"
			fmt.Println(wifiStatus, "open wifi")
		}

		if h := now.Hour(); h == 4 || h == 5 || h == 6 || h == 7 {
			time.Sleep(time.Minute * 15)
		} else {
			time.Sleep(time.Second * sleepTs)
		}

		out := getList(now.Format("2006-01-02 15:04:05"))
		f.WriteString(openWIFI + string(out) + "\n")
		f.Close()
	}
}

func openWifi() {
	cmd := exec.Command("networksetup", "-setairportpower", "en0", "on")
	cmd.CombinedOutput()
}

func checkWifiStatus() string {
	cmd := exec.Command("networksetup", "-getairportpower", "en0")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Sprintf("执行失败 %v", err)
	}
	return string(out)
}

func getList(timestamp string) string {
	cmd := exec.Command("sudo", "-S", "airport", "-s")
	stdin, _ := cmd.StdinPipe()
	go func() {
		defer stdin.Close()
		io.WriteString(stdin, "Qiu118188\n")
	}()

	out, _ := cmd.CombinedOutput()
	out = bytes.Replace(out, []byte("Password:"), nil, -1)

	lines := bytes.Split(out, []byte("\n"))
	var nlines string
	for k, v := range lines {
		if k == 0 {
			continue
		}

		str := strings.TrimSpace(string(v))
		x := strings.Split(str, " ")
		if len(x) < 3 {
			continue
		}
		nlines += x[0] + " / " + x[1] + " / " + x[2] + "\n"
	}

	s := "======== Scan at " + timestamp + " ========\n"
	return s + nlines
}
