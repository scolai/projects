// Create a program that takes multiple inputs and outputs them in sentences

package main
import "fmt"

func main() {
  
  var name string
  var age int
  var favourite string
  
  fmt.Print("Hello, what is your name? ")
  _, err := fmt.Scan(&name)
  if err != nil { panic("Error") }
  
  fmt.Print(name, ", how old are you? ")
  _, err1 := fmt.Scan(&age)
  if err1 != nil { panic("Error") }

  fmt.Print("What is your favourite pet? ")
  _, err2 := fmt.Scan(&favourite)
  if err2 != nil { panic("Error") }

  fmt.Print("Hello, ", name, ". You are ", age, " years old and your favourite pet is a ", favourite, ".\n")
}