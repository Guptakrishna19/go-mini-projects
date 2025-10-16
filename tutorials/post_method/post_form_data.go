// package main

// import (
// 	"fmt"
// 	"io"
// 	"net/http"
// 	"net/url"
// )

// func post_form_data(post_url string){
// 	data :=url.Values{}
// 	data.Add("name","krish")
// 	data.Add("age","24")
// 	data.Add("company","Arvasit")
// 	resp,err := http.PostForm(post_url,data)
// 	if err != nil{
// 		panic(err)
// 	}
// 	respData,err := io.ReadAll(resp.Body)
// 	if err != nil{
// 		panic(err)
// 	}
// 	fmt.Println("post data :",string(respData))
// 	defer resp.Body.Close()
// }