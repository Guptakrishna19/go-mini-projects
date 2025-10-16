package main

import (
	"fmt"
	"math/rand"
)

func main(){
	fmt.Println("switch case demo!!")
	diceValue :=rand.Intn(6)+1
	switch diceValue{
	case 1:
		fmt.Println("value 1 of dice:")
	case 2:
		fmt.Println("value 2 of dice:")
	case 3:
		fmt.Println("value 3 of dice:")
	case 4:
		fmt.Println("value 4 of dice:")
	case 5:
		fmt.Println("value 5 of dice:")
	case 6:
		fmt.Println("value 6 of dice:")
	default:
		fmt.Println("value default of dice:")
		
	}
}