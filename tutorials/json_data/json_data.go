package main

import (
	"encoding/json"
	"fmt"
)

type Course struct{
	name string
	price int
	platform string
	password string
}
func main(){
	println("Json Data !!")
	encodeJson()
}
func encodeJson(){
	courses := []Course{
		{ "krish",299,"www.test.com","admi!23"},
		{ "krishi",99,"22","ajdjs"},
	}
	jsonData,err := json.Marshal(courses)
	if err != nil{
		panic(err)
	}
	fmt.Println(string(jsonData))
}

package main

import (
	"encoding/json"
	"fmt"
)

type Course struct {
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Platform string `json:"platform"`
	Password string `json:"password"`
}

func main() {
	fmt.Println("Json Data !!")
	encodeJson()
}

func encodeJson() {
	courses := []Course{
		{"krish", 299, "www.test.com", "admi!23"},
		{"krishi", 99, "22", "ajdjs"},
	}

	// MarshalIndent returns []byte, so convert to string
	jsonData, err := json.MarshalIndent(courses, "", "\t")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(jsonData))
}
