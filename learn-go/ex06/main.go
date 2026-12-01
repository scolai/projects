// Add the 'main' package that is required for all Go programs
  package main

// Import the relevant 'fmt' package that allows printing to screen
  import "fmt"

// Create the 'main' function that is required for all Go programs
// Add to the 'main' function the variables to be printed out onto the screen
  func main() {
    age := 61
    name := "Scott"
    spouse := "Masayo"
    spouseAge := 65
    // Add to the 'main' function the fmt Println to print variable values out to the screen
    fmt.Println("My name is", name, "and I am", age, "years old.")
    fmt.Println("My wife's name is", spouse, "and she is", spouseAge, "years old.")
    fmt.Println("Our ages add up to", age + spouseAge )
    fmt.Println("Our average age is", (age + spouseAge)/2)
  }
