package main
import "fmt"
func main(){
	fmt.Println("maps for us:")
	var language = make(map[int]string)
	language[0]="Krishna"
	language[1]="krishi"
	fmt.Println("language:",language) // Print all the values 
	fmt.Println("accessing value:",language[0]) //accessingthe particular value from the map

	// deleting the value from map 
	delete(language,0)
	fmt.Println("after delte of a value:",language)

	// loop through the map 
	for key,value := range language{
		fmt.Printf("for key %v value is %v",key,value)
	}
}
