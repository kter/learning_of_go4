package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"golang.org/x/text/width"
)

func main() {
	var exp string
	if n := len(os.Args); 2 <= n {
		for i := 1; i < n; i++ {
			exp += os.Args[i]
		}
		calculateAndPrintValue(exp)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		exp = scanner.Text()
		if exp == "" {
			return
		}
		calculateAndPrintValue(exp)
	}
}

func calculateAndPrintValue(exp string) error {
	expOrigin := exp
	exp = replaceChars(exp)
	if (exp != expOrigin) {
		fmt.Printf("次の計算をします: %s\n", exp)
	}
	result, err := calculate(exp)
	if err != nil {
		fmt.Println("計算できませんでした。")
	} else {
		fmt.Printf("%s\n", result)
	}
	return err
}

func replaceChars(exp string) string {
	exp = width.Fold.String(exp)

	re := regexp.MustCompile(`[xX]`)
	exp = re.ReplaceAllString(exp, "*")

	re = regexp.MustCompile(`[,、､]`)
	exp = re.ReplaceAllString(exp, "")

	re = regexp.MustCompile(`[。｡．]`)
	exp = re.ReplaceAllString(exp, ".")

	exp = strings.ReplaceAll(exp, "÷", "/")

	return exp
}
