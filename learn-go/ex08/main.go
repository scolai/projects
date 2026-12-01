// add the 'main' package, required for all Go projects
package main

// import the 'fmt' package, required for printing variable values out to the screen
import "fmt"

// create the 'main' function, required for all Go projects
// run a series of if,  else if statements which combine the boolean variables and print each out to the screen
func main() {
  // create variables for 'sunshine' and 'true', both booleans
  var sunshine bool
  var rain bool
  if !rain && !sunshine {
    fmt.Println("There is no weather today at all!")
  } else if !rain && sunshine {
    fmt.Println("Today is a good day to be outside.")
  } else if rain && !sunshine {
    fmt.Println("Today is a good day to stay inside.")
  } else if rain && sunshine {
    fmt.Println("It's raining but will likely clear up later")
  } else {
    fmt.Println("Not sure what to do")
  } 
}

