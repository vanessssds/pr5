package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var version = "0.3.1"

func readFirstLine(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return "unknown"
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if sc.Scan() {
		return strings.TrimSpace(sc.Text())
	}
	return "unknown"
}

func uptime() string {
	fields := strings.Fields(readFirstLine("/proc/uptime"))
	if len(fields) == 0 {
		return "unknown"
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return "unknown"
	}
	return (time.Duration(secs) * time.Second).Round(time.Second).String()
}

func loadAverage() string {
	fields := strings.Fields(readFirstLine("/proc/loadavg"))
	if len(fields) < 3 {
		return "unknown"
	}
	return strings.Join(fields[:3], " ")
}

// memory возвращает MemTotal и MemAvailable в МиБ.
func memory() (total, avail int) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		parts := strings.Fields(sc.Text())
		if len(parts) < 2 {
			continue
		}
		kb, _ := strconv.Atoi(parts[1])
		switch parts[0] {
		case "MemTotal:":
			total = kb / 1024
		case "MemAvailable:":
			avail = kb / 1024
		}
	}
	return
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("hostsnap %s\n", version)
		return
	}

	host, _ := os.Hostname()
	total, avail := memory()

	fmt.Println("--- hostsnap ---")
	fmt.Printf("%-10s %s\n", "host:", host)
	fmt.Printf("%-10s %s\n", "kernel:", readFirstLine("/proc/sys/kernel/osrelease"))
	fmt.Printf("%-10s %s/%s, %d CPU\n", "platform:", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	fmt.Printf("%-10s %s\n", "uptime:", uptime())
	fmt.Printf("%-10s %s\n", "load:", loadAverage())
	fmt.Printf("%-10s %d MiB free of %d MiB\n", "memory:", avail, total)
}
