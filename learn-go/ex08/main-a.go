// add the 'main' package, required for all Go projects
package main

// import the 'fmt' package, required for printing variable values out to the screen
import "fmt"

// create the 'main' function, required for all Go projects
// create variables for 'sunshine' and 'true', both booleans


func main() {
  sunshine := true
  rain := true
  dog := true

// run a series of if,  else if statements which combine the boolean variables and print each out to the screen
// run an if-statement for when no rain and no sunshine are true
  if !rain && !sunshine && dog {
    fmt.Println("There's no weather at all today.")
    }  else if !rain && sunshine {
        fmt.Println("Today's a good day for a walk.")
    } else if rain && !sunshine {
        fmt.Println("It's a good day to stay inside.")
    } else {
      fmt.Println("That's all, folks!")
    }
}