package main

import "fmt"

func swap(a int, b int) (int, int) {
  return b, a
}

func MustOpen(filename string) os.File {
  theFile, err := os.Open(filename)
  if err != nil { log.Fatal("failed to open") }
  return theFile
}

func main() {
  x := 1
  y := 2

  fmt.Println(x, y)

  x, y = swap(x, y)
  fmt.Println(x, y)
}