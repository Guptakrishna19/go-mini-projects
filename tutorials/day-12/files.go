package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)
func main(){
	fmt.Println("working on files!!")
	content :="Hey krish from this side !!"
	file,err := os.Create("./myFile.txt")
	if err !=nil{
		fmt.Printf("we got the error !!")
		panic(err)
	}
	data,err :=io.WriteString(file,content)

	if err !=nil{
	fmt.Printf("we got the error !!")
	panic(err)
	}
	fmt.Println("data which is stored inside file:",data)
	defer file.Close()
	// readig file cotecontent
	readFile("./myFile.txt")
}

func readFile(filePath string){
	fmt.Println("reading file !!")
	read,err :=ioutil.ReadFile(filePath) // to read the file content in byte format
	if err != nil{
		panic(err)
	}
	fmt.Println(read)

}