package main

import "fmt"

func Hello(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty name")
	}

	return fmt.Sprintf("Hello, %s!", name), nil
}
