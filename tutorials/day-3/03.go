package main
import "fmt"

func main(){
// definingg slice 
var sliceValues = []string{"Krishna","jayalaxmi","krishi","kalpesh","sakshi"}
fmt.Println("the value of slice is :",sliceValues)
fmt.Print("after appending the more values")
sliceValues = append(sliceValues, "pratik","chaitaya")
fmt.Println("the value of slice after append :",sliceValues)
// another way to defiine slice 
var highScore = []string{}

highScore = append(sliceValues[:2]) //slicing
fmt.Println("another way to decared slice :",highScore)
}