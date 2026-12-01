package main

import "fmt"

// OBP (on-base percentage) (H+BB+HBP)/(AB+BB+HBP+SF).
func OBP(hits float32, bb float32, hbp float32, ab float32, bb1 float32, hbp1 float32, sf float32) float32 {
  obp := (hits + bb + hbp) / (ab + bb1 + hbp1 + sf)
  fmt.Println("OBP =", obp)
  return obp
}

// SLG (slugging percentage) TB / AB (TB = 1B + 2×2B + 3×3B + 4×HR)
func SLG(b1 float32, b2 float32, b3 float32, hr float32, ab float32) float32 {
  tb := b1 + (2 * b2) + (3 * b3) + (4 * hr)
  slg := tb / ab
  fmt.Println("Slugging percentage =", slg)
  return slg
}

// WHIP (Walks and hits allowed per appearance)  bb + h / ip
func WHIP(bb float32, hits float32, ip float32) float32 {
  whip := (bb + hits) / ip
  fmt.Println("WHIP =", whip)
  return whip
}


// ERA (earned runs allowed per appearance) earned runs x 9 / ip

func main() {
  OBP(200, 50, 13, 560, 50, 13, 22)
  SLG(188, 34, 13, 18, 533)
  WHIP(38, 60, 89.333)
}