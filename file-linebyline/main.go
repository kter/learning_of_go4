package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var rel = regexp.MustCompile(`[,、､，､] *`)

func main() {
	data, _ := os.Open("testdata/dict2.txt")
	defer data.Close()

	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		s := scanner.Text()
		if s == "" || s[0:1] == "#" {
			continue
		}
		columns := strings.Split(s, "|")
		if len(columns)!=2 {
			continue
		}
		eng := columns[0]
		jpn := columns[1]
		translations := rel.Split(jpn, -1)
		for _, translation := range translations {
			fmt.Printf("%s|%s\n", eng, translation)
		}
	}
}