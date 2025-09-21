package main

import (
	"fmt"
	"strconv"
)

func main() {
	answer := 4

	fmt.Print("和当てゲームです。1以上10以下の整数を半角で入力してください: ")
	var inp string
	fmt.Scanln(&inp)
	num, err := strconv.Atoi(inp)
	if err != nil || num < 1 || num > 10 {
		fmt.Println("1以上10以下の整数を入力してください。")
	} else if num == answer {
		fmt.Println("正解です！")
	} else {
		fmt.Println("不正解です。")
	}
}