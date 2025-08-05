package main

import (
	"log"
)

func startPanic() {
	panic("This is a panic!")
}

func main() {
	role := "user"

	defer func(string) {
		if r := recover(); r != nil {
			switch role {
			case "admin":
				log.Printf("recovered from panic: %s\n", r)
			default:
				log.Println("Operation could no be completed, contact admin")
			}
		}

	}(role)
	startPanic()

	log.Println("This is never executed")
}
