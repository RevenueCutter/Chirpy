package main

import (
	"log"
	"net/http"
)


func main() {
	serveMux := http.NewServeMux()
	srv := &http.Server{
		Addr: ":8080",
		Handler: serveMux,
	}
	log.Fatal(srv.ListenAndServe())

}
