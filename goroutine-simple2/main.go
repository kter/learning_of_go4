package main

import "fmt"

func main() {
	ch := make(chan string)
	go sub(ch)

	s := <- ch
	fmt.Println("reading from ch: ", s)

	<- ch

	s = <- ch
	fmt.Println("reading from ch: ", s)
}

func sub(c3 chan<-string) {
	s1 := "msg1"
	fmt.Println("writing to ch: ", s1)
	c3 <- s1

	s1 = "msg2"
	fmt.Println("writing to ch: ", s1)
	c3 <- s1

	s1 = "msg3"
	fmt.Println("writing to ch: ", s1)
	c3 <- s1
}