package main

import (
	"fmt"
	"io"
	"net/http"

)

var url1 string= "https://www.google.com/search?sca_esv=53a9b0789629cd9b&rlz=1C5CHFA_enIN1152IN1152&q=krishi+devani&source=lnms&fbs=AIIjpHwdlVWI4oi2g38E8_BbusNm3pTf6ItdW8-u0JVVBgXow2SS4XfWu_GDEb99WFnlrQRvFr3eMHb1LywUKXZk83xhZkMRxkUEXyPmLX4RD904Pyisv1BT4-jBM6_9ipAxpipzLIrnIEqUKXtwehesT_WWje0gopurZjciGXq_eoD398hRBfs31g9uYeAuVMiDnH1AompsMeHzVd8z6cjZHs-kXfRKMq6FotU205DTlLxQ-Y-MAv8&sa=X&ved=2ahUKEwjskdP8rqOQAxXRSWwGHbYBGQUQ0pQJegQICRAB&biw=1680&bih=962&dpr=2"
func main(){
	fmt.Print("working with url !!")
	response,err :=http.Get(url1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("response is of type : %T\n",response)
	defer response.Body.Close()
	databyte,err :=io.ReadAll((response.Body))
	if err !=nil{
		panic(err)
	}
	content :=string(databyte)
	fmt.Println("response body is :",content)
	urlInfo(url1)
}