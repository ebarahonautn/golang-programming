package main

import "fmt"

type MessageLogError struct{}

func (e *MessageLogError) Error() string {
	return "message received but not logged"
}

type TCPError struct{}

func (e *TCPError) Error() string {
	return "network connection refused"
}

func SaveMessageError(val int) error {
	if val == 1 {
		return &TCPError{}
	} else if val == 2 {
		return &MessageLogError{}
	} else {
		return nil
	}
}

func main() {
	switch err := SaveMessageError(3); err.(type) {
	case nil:
		fmt.Println("Message received and logged successfully")
	case *TCPError:
		fmt.Printf("Networkk error: %v", err)
	case *MessageLogError:
		fmt.Printf("Message Log error: %v", err)
	}
}
