// Create a small program that captures user input via fmt.Scan() and prints it as output

package main
import "fmt"

// Create a function to print initial prompt and capture user input. Use a method to handle errors.
// This function receives no arguments and returns a string.
func ReadName() string {
  // create a local variable to contain user string input
  var name string

  // Create a prompt to ask for user input, using fmt.Print
  fmt.Print("What is your name? ")

  // Create the fmt.Scan() method for capturing user input. Use the address to the local variable assigned to this value.
  // To check user input for error, assign fmt.Scan() to _, err
  _, err := fmt.Scan(&name)

  // Run if-statement to check if user entered more than one name. If more than one name entered, run panic().
  // Run if-statement to check for error in user input. If err is nil run panic(), place a message inside panic()
  if err != nil { panic("Wrong entry") }

  // return string 
  return name
}

// Create main(), add to it a local variable which value contains user input, to then be printed out.
func main() {
  name := ReadName()
  fmt.Println("Hello,", name)
}