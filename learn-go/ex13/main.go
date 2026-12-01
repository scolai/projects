package main

import "fmt"

// Create a function that prints my name and age
func MyNameAge(name string, age int) {
  myName := name
  myAge := age
  fmt.Println("My name is", myName, "and I am", myAge, "years old.")
  return
}

func DoNothing() {
  a := 1
  fmt.Println(a)
}

func main() {
  MyNameAge("Scott", 61)
  a := 100
  DoNothing()
  fmt.Println(a)
}