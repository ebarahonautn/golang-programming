package main

import (
	"fmt"

	"example.local/demo/data/data"
)

const (
	dbUser    = "root"
	dbPass    = "P@ssword"
	dbName    = "company"
	dbAddress = "localhost:3306"
)

func main() {
	err := data.InitDB(fmt.Sprintf("%s:%s@tcp(%s)/%s", dbUser, dbPass, dbAddress, dbName))
	if err != nil {
		errHandle(err)
	}

	emp, err := data.GetEmployees()
	if err != nil {
		errHandle(err)
	}
	for _, rs := range emp {
		fmt.Printf("%+v\n", rs)
	}
	fmt.Printf("We have %v people in our db!\n", len(emp))
}

func errHandle(err error) {
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
