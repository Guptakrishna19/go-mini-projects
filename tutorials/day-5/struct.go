package main
import "fmt"

func main(){
	fmt.Println("structure demo!!")
	type User struct{
		name string
		age int
		class string
	}
	krish :=User{"krish",24,"TYBSCIT"}
	fmt.Println("user details:",krish)
	fmt.Printf("user details with their actual variable name is :%+v\n",krish)
}