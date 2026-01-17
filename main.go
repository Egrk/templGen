package main

import (
	"log"
)

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatal(err)
	}

	err = server.Serve()
	if err != nil {
		log.Fatal(err)
	}
}
