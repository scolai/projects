// using only a variable, goto and if-statement loop 10 times
package main

import "fmt"

func main() {
  var counter int

  for counter <= 10 {
    fmt.Println("looping", counter)
    counter++
  }
  fmt.Println("----------First loop ended")

  for counter := 1; counter <= 10; counter++ {
    fmt.Println("looping", counter)
  }
  fmt.Println("----------Second loop ended")
}