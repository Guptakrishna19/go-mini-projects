package main
import "fmt"
func main(){
	fmt.Println("Lets learn function!!")
	greeting()
	fmt.Println(add(7,9))
	fmt.Print(proAdder(7,4,5,0,9))
}
func add(val1 int,val2 int) int  { // int is function signature
	return val1+val2
}
func greeting(){
	fmt.Println("hello laxmi!!")
}
func proAdder(values ...int) int{
	total:=0
	for _,value:=range values{
		total += value
	}
	return total
}