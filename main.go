package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	err := openFile("notexist.txt")

	// Before Go 1.26: using errors.As
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		fmt.Println("As:     ", pathErr.Path)
	}

	// Go 1.26: using errors.AsType (type-safe and faster)
	if pathErr, ok := errors.AsType[*os.PathError](err); ok {
		fmt.Println("AsType: ", pathErr.Path)
	}
}

func openFile(name string) error {
	_, err := os.Open(name)
	return err
}
