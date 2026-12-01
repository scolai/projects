// Create a small program that asks user's name in the command line. The user responds by entering a name. The program takes that input and adds it to an existing line of text and prints both out.
// >What is your name? <user enters name>
// >Thank you for your participation, <user's name>


package main

import "fmt"


// 1. Create a function to obtain user's name from command line. It takes no arguments and returns a string.


func ReadName() string {
  // a. Ask for user's name via fmt Print (use Print to keep prompt and user input on same command line)
  fmt.Print("What is your name? ")
  // b. Create a variable to contain the user input
  var name string
  // 2. Create fmt.Scan() containing the address to the variable
  // a. assign fmt.Scan() to _, err
  _, err := fmt.Scan(&name)

  // 3. Create an if-statement to handle errors 
  // a. assign panic function to err
  // b. add a message to panic() to appear on command line
  if err != nil { panic("Wrong!") }
  // 4. return the variable to pass it on to main()
  return name
}


// Create main()
// add local variable to handle user's input, assign to it the function created to read the user's input
// Print out a line that adds the user's input variable

func main() {
  name := ReadName()
  fmt.Println("Thank you for your participation", name)
}