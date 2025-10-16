package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main(){
	const url string ="http://127.0.0.1:7000/post_data"
	const form_url string = "http://127.0.0.1:7000/post_form"
	println("post method !!")
	post(url)
	post_form_data(form_url)
}

func post(url string){
	requestBody := strings.NewReader(
		`{
			"name":"krish",
			"age" :24,
			"company":"Arvasit"
		}`,
	)
	resp,err := http.Post(url,"application/json",requestBody)
	if err != nil{
		panic(err)
	}
	respData,err := io.ReadAll(resp.Body)
	if err != nil{
		panic(err)
	}
	fmt.Println("post data :",string(respData))
	defer resp.Body.Close()
}

func post_form_data(post_url string){
	data :=url.Values{}
	data.Add("name","krish")
	data.Add("age","24")
	data.Add("company","Arvasit")
	resp,err := http.PostForm(post_url,data)
	if err != nil{
		panic(err)
	}
	respData,err := io.ReadAll(resp.Body)
	if err != nil{
		panic(err)
	}
	fmt.Println("post data :",string(respData))
	defer resp.Body.Close()
}