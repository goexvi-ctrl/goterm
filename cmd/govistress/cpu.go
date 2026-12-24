package main

import (
	"os/exec"
	"strconv"
	"strings"
)

// cpu returns the CPU seconds process pid has used.
func cpu(pid int) float64 {
	out, err := exec.Command("ps", "-o", "time=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0
	}
	t := 0.0
	for _, f := range strings.Split(strings.TrimSpace(string(out)), ":") {
		v, _ := strconv.ParseFloat(f, 64)
		t = t*60 + v
	}
	return t
}

// sample returns the govi functions sample(1) saw on the stack of process pid.
func sample(pid int) string {
	out, _ := exec.Command("sample", strconv.Itoa(pid), "1", "-mayDie").Output()
	var o []string
	for _, l := range strings.Split(string(out), "\n") {
		if strings.Contains(l, "govi/") || strings.Contains(l, "main.") {
			o = append(o, strings.TrimSpace(l))
		}
		if len(o) > 60 || strings.HasPrefix(l, "Total number") {
			break
		}
	}
	return strings.Join(o, "\n")
}
