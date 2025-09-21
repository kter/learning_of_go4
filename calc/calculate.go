package main

import (
	"fmt"
	"os/exec"
	"strings"
)

func calculate(exp string) (string, error) {
	command := fmt.Sprintf("echo \"%s\" | bc -l", exp)
	result, err := exec.Command("sh", "-c", command).Output()
	if err != nil {
		return "", err
	}
	r := string(result)
	r = strings.TrimRight(r, "\n")
	return r, err
}