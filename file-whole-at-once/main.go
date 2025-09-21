package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const path1 = "testdata/dict.txt"

func main() {
	allData, err := os.ReadFile(path1)
	if err != nil {
		log.Fatal(err)
	}

	s := string(allData)
	s = strings.ReplaceAll(s, "//", "##")
	s = strings.ReplaceAll(s, "\t", "|")
	fmt.Printf("%s", s)
}