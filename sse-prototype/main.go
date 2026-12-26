package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request){
	fmt.Println("In Home")
	fmt.Println("Method:", r.Method)
    fmt.Println("URL:", r.URL.Path)

}


func main(){
	http.HandleFunc("/", homeHandler)
	fmt.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)

}



