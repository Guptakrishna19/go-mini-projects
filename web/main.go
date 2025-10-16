package main

import (
	"fmt"
	"net/http"
)

func sayHello(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/hello" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	if r.Method != "GET" {
		http.Error(w, "Method Not Supported!!", http.StatusMethodNotAllowed)
		return
	}

	// Respond with a message
	fmt.Fprintln(w, "Hello, Krish! Welcome to Go Web Server 🚀")
}
func dashboard(w http.ResponseWriter,r *http.Request){
	fmt.Fprintln(w,"Welcome to dashboard !!!")
}
func formData(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/form" {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method Not Supported!!", http.StatusMethodNotAllowed)
		return
	}

	// Respond with a message
	fmt.Fprintln(w, "Hello, Krish! Welcome to Go Web Server 🚀")
	name :=r.FormValue("name")
	add :=r.FormValue("add")
	fmt.Fprintf(w,"form data name:%v and address :%v",name,add)
}
func main() {
	fmt.Println("Starting server at http://localhost:8080")

	// Serve static files from the folder "web-server"
	fileServer := http.FileServer(http.Dir("./web-server"))
	http.Handle("/", fileServer)

	// Handle /hello endpoint
	http.HandleFunc("/hello", sayHello)
	// dashboard endpoint 
	http.HandleFunc("/dashboard",dashboard)
	// form data hadle fuction 
	http.HandleFunc("/form",formData)
	// Start the HTTP server
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
