package main

import (
	"fmt"
	"net/http"
	"time"
)

func homeHandler(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/"{
		http.NotFound(w, r)
		return
	}
	fmt.Println("In Home")
	fmt.Println("Method:", r.Method)
    fmt.Println("URL:", r.URL.Path)

}


func eventHandler(w http.ResponseWriter, r *http.Request){
	if r.URL.Path != "/events"{
		http.NotFound(w, r)
		return
	}
	fmt.Println("In Event")
	fmt.Println("Method:", r.Method)
    fmt.Println("URL:", r.URL.Path)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)
	if !ok{
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
	}

	for i:=1; i<=10; i++{
		fmt.Fprintf(w, "data: Message %d\n\n", i)
		flusher.Flush()
		time.Sleep(1 * time.Second)
	}
}

func main(){
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/events", eventHandler)
	fmt.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)

}



