package main

import "fmt"

func main() {
  loop := true
  noLoop := false

    if loop && !noLoop {
      for i := 1; i <= 10; i++ {
        fmt.Println("loop", i)
      }
    }
}
