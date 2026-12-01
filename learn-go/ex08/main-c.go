package main

import "fmt"

func main() {
  var rain bool
  var sunshine = true
  var dog = true

  if !rain && !sunshine && dog {
    fmt.Println("I have no weather but I have a dog")
  } else if !rain && sunshine && dog {
    fmt.Println("Great day to take Roch for a walk!")
  } else if rain && !sunshine && dog {
    fmt.Println("Maybe not a good day for a walk")
  } else if rain && sunshine && dog {
    fmt.Println("Will take a chance and see if it clears up")
  } else {
    fmt.Println ("Not sure what's happening")
  }
}
