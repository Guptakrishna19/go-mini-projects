package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main(){
	fmt.Print("welcome !!")
	fmt.Print("Give rating:")
	reader := bufio.NewReader(os.Stdin)
	res, _:= reader.ReadString('\n')
	fmt.Print("You Gave:",res)
	resFloat,err :=strconv.ParseFloat(strings.TrimSpace(res),8)
	fmt.Print("float value:",resFloat)
	if err != nil {
		fmt.Print("you got an error !!",err)
	}else{
		fmt.Print("float value=",resFloat)
	}
}
