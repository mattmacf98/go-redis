package main

import (
	"log"
)

func main() {
	if err := Run(":6379"); err != nil {
		log.Fatal(err)
	}
}
