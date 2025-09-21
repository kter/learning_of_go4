package main

import (
	"fmt"
	"math/rand"
	"strconv"
)

func main() {
	answer := getTheNumber()

	for count:=1; ; count++ {
		printPrompt(count)

		if num, err := readUserAnswer();
		err != nil || num < 1 || num > 10 {
			fmt.Println("1以上10以下の整数を入力してください。")
		} else if num != answer {
			fmt.Println("不正解です。")
		} else {
			printSuccessMessage(count)
			break
		}
	}
}

func getTheNumber() int {
	num := rand.Intn(10) + 1
	return num
}

func printPrompt(count int) {
	if count == 1 {
		fmt.Println("和当てゲームです。")
	}
	fmt.Printf("1以上10以下の整数を入力してください: (%v回目)\n", count)
}

func readUserAnswer() (int, error) {
	var inp string
	fmt.Scanln(&inp)
	return strconv.Atoi(inp)
}

func printSuccessMessage(count int) {
	if count == 1 {
		fmt.Printf("正解です！1回目で当たりました！\n")
	} else {
		adverb := ""
		if 7 < count {
			adverb = "やっと"
		}
		fmt.Printf("正解です！%v回目で%s当たりました！\n", count, adverb)
	}
}