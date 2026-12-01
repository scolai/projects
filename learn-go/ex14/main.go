package main

import (
  "fmt"
  "log"
)

func PrintThis(thing string) {
  fmt.Println(thing)
}

func main() {
  PrintThis("START")
  defer log.Fatal()
  defer PrintThis("one")
  defer PrintThis("two")
  defer PrintThis("three")
  defer PrintThis("four")
  defer PrintThis("five")
  PrintThis("END")
}