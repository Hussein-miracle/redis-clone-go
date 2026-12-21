package main

import "fmt"

func main() {
	s := NewStore()
	s.Set("a", "10")

	_, exists := s.Get("a")

	fmt.Print(exists)
}