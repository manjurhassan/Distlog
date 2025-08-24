package main

import (
	"log"

	"commitlogit/src/logit"
)

func main() {
	srv := logit.NewHttpServer(":8080")
	log.Fatal(srv.ListenAndServe())
}
