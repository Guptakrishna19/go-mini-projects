package main

import (
	"fmt"
	"io"
	"net/http"
	
)

const getUrl string ="http://127.0.0.1:7000" 
func main(){
	fmt.Println("get method ")
	checkHealth(getUrl)
}
func checkHealth(url string){
	response,err := http.Get(url)
	if err != nil{
		panic(err)
	}
	fmt.Println("status code :",response.StatusCode)
	responseData,err := io.ReadAll(response.Body)
	fmt.Println("respose data -->",string(responseData))
	defer response.Body.Close()
}
