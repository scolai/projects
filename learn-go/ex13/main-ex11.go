package main

import ("fmt")

// Add a string of numbers derived from functions, using addition, subtraction, multiplication and division

func Add(a float32, b float32) float32 {
  return a + b * (a - b)
}

func Sub(a float32, b float32) float32 {
  return a - b
}

func Mult(a float32, b float32) float32 {
  return a * b
}
func Div(a float32, b float32) float32 {
  return a / b
}

// modulus

// square of a sum (a + b)² = a² + 2ab + b²
func SquareOfSum(a float32, b float32) float32 {
  x := (a * a) + (2 * (a * b)) + (b * b)
  fmt.Println("The square of the sum of", a, "and", b, "is", x)
  return x
}

// square of a difference (a - b)² = a² - 2ab + b²
func SquareOfDiff(a float32, b float32) float32 {
  x := (a * a) - (2 * (a * b)) + (b * b)
  fmt.Println("The square of a difference between", a, "and", b, "is", x)
  return x
}

// difference of squares a² - b² = (a - b)(a + b)
func DiffOfSquares(a float32, b float32) float32 {
  x := (a - b) * (a + b)
  fmt.Println("The square of squares of", a, "and", b, "is", x)
  return x
}

// area of a triangle 1/2bh (where b is base and h is height)
func AreaTriangle(base float32, height float32) float32 {
  area := 0.5 * base * height
  fmt.Println("The area of a triangle where", base, "is the base and", height, "is the height is", area)
  return area
}

// average of 5 numbers
func Ave(a float32, b float32, c float32, d float32, e float32) float32 {
  ave := (a + b + c + d + e) / 5
  fmt.Println("The average of", a, b, c, d, e, "is", ave)
  return ave
}

// distance d = rate x time
func Dist(rate float32, time float32) float32 {
  distance := rate * time
  fmt.Println("The distance where the rate of speed is", rate, "mph", "and the time to travel is", time, "hours is", distance, "miles.")
  return distance
} 

// convert hours into seconds
func HoursToSeconds(hours float32) float32 {
  seconds := hours * 60 * 60
  fmt.Println(hours, "hour(s) =", seconds, "seconds.")
  return seconds
}

// time to travel the length of the atmosphere (250 miles) at rate of reentry (40000 mph) t = d / r
func ReentryTime(distance float32, speed float32) float32 {
  time := distance / speed
  seconds := time * 60 * 60
  fmt.Println("The time to travel the length of the atmosphere", distance, "at the rate of reentry", speed, "is", time, "hours or", seconds, "seconds." )
  return time
}

// convert celsius to fahrenheight F = 9 / 5 * C + 32
func ConvertCelFahr(celsius float32) float32 {
  fahr := (celsius * 9 / 5) + 32
  fmt.Println(celsius, "C", "=", fahr, "F.")
  return fahr
}


func main() {
  x := Add(Sub(3, 4), Mult(8, Div(5, Div(5, Sub(88, 4)))))
  fmt.Println("The result is", x) 
  SquareOfSum(5, 8)
  SquareOfDiff(5, 8)
  DiffOfSquares(5, 8)
  AreaTriangle(8, 5)
  Ave(5, 4, 3, 2, 1)
  Dist(75, 3.5)
  HoursToSeconds(1)
  ReentryTime(200, 40000)
  ConvertCelFahr(20)
}