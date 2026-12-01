package main

import (
  "fmt"
)

func main() {
  age := 61
  name := "Zed Sharpe"
  height := 6.1
  var mind complex64
  trueFalse := true
  sum := 10 - 5
  var happyFace rune
  happyFace = '😀'

  fmt.Println("age:", age)
  fmt.Println("name", name)
  fmt.Println("height", height)
  fmt.Println("mind", mind)
  fmt.Println("boolean", trueFalse)
  fmt.Println("10 - 5 =", sum)
  fmt.Println("age / (10 - 5) =", age / sum)
  fmt.Println("Happy face", happyFace)
  fmt.Println("float64 + string", height + name)
}