// create a loop that generates a fibonacci sequence

package main

import "fmt"

func main() {
  for i := 0; i < 200; i++ {
    for k := 1; k < 200; k++ {
      n := i + k
      fmt.Println("Fibonacci number is", n)
    }
  }
}

// sequence requires adding previous two values to find their sum
// i need a variable to contain the value 0
// i need a variable to contain the value 1
// i need a means to print those values, plus their sum eg 0, 1, 1
// i need a means by which to update each value 