package main

import (
	"fmt"
	"math/rand"
	"strconv"
)

func main() {
	answer := getTheNumber()

	loop:
		for count := 1; ; count++ {
			printPrompt(count)
			switch num, err := readUserAnswer(); {
			case err != nil || num < 1 || num > 10:
				fmt.Println("1以上10以下の整数を入力してください。")
			case num != answer:
				fmt.Println("不正解です。")
			default:
				printSuccessMessage(count)
				break loop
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
	adverb := ""
	switch {
	case count == 1:
		fmt.Printf("正解です！1回目で当たりました！\n")
	case 7 < count:
		adverb = "やっと"
		fallthrough
	default:
		fmt.Printf("正解です！%v回目で%s当たりました！\n", count, adverb)
	}
}