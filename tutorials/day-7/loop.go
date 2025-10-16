package main
import "fmt"
func main(){
	fmt.Println("loop tutorial!!")
	var days=[10]string{"sunday","monday","tuesday","wednesday","thursday","friday","saturday"}
	// days=append(days,"sunday","monday","tuesday","wednesday","thursday","friday","saturday")
	fmt.Println(days)
	// 1st method to loop 
	for i:=0; i<len(days); i++ {
		fmt.Println("using loop :",days[i])
	}
	// 2nd method to loop using range 
	for i := range days{
		fmt.Println("loop using range:",days[i])
	}
	for idx,val := range days{
		fmt.Printf("the index %v has value %v\n",idx,val)
	}
	num :=1
	for num < 10 {
		if num == 3{
			num++
			continue
		}
		if num==6{
			goto lco //using goto statement 
		}
		fmt.Println("the number is ",num )
		num++
	}
	lco:  // declaring goto statement
		fmt.Print("Jumpin to goto:")
}