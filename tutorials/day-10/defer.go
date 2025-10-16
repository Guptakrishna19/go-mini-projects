package main
import "fmt"
func main(){
	/*
	defer keyword is used to delay the execution of a function until 
	the surrounding function returns — no matter how that return happens (normal return, error, or panic).
	it is follow lifo algorithm.
	*/
	defer fmt.Println("hello")
	defer fmt.Println("one")
	defer fmt.Println("two")
	fmt.Println("world")
	myDefer()
}
func myDefer(){
	for i:=0;i<5;i++ {
		defer fmt.Print(i)
	}
}

// output will be world 01234 two one hello