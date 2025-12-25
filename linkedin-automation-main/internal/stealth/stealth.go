// Package stealth implements various anti-detection and human-like behavior simulation techniques
package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// RandomDelay generates a random delay between min and max milliseconds
func RandomDelay(min, max int) time.Duration {
	rand.Seed(time.Now().UnixNano())
	delay := rand.Intn(max-min+1) + min
	return time.Duration(delay) * time.Millisecond
}

// MoveMouseToElement simulates human-like mouse movement to an element
func MoveMouseToElement(page *rod.Page, element *rod.Element) {
	// Move mouse to element with human-like behavior
	page.Mouse.MoveTo(proto.Point{X: rand.Float64() * 100, Y: rand.Float64() * 100})
}

// simulateHumanMouseMovement simulates realistic mouse movement using bezier curves
func simulateHumanMouseMovement(page *rod.Page, start, end *proto.Point) {
	// Calculate distance
	dx := end.X - start.X
	dy := end.Y - start.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	// Determine number of steps based on distance
	steps := int(distance / 5)
	if steps < 10 {
		steps = 10
	}
	if steps > 100 {
		steps = 100
	}

	// Generate control points for bezier curve
	control1 := &proto.Point{
		X: start.X + dx*0.3 + float64(rand.Intn(50)-25),
		Y: start.Y + dy*0.3 + float64(rand.Intn(50)-25),
	}
	
	control2 := &proto.Point{
		X: start.X + dx*0.7 + float64(rand.Intn(50)-25),
		Y: start.Y + dy*0.7 + float64(rand.Intn(50)-25),
	}

	// Move mouse along the bezier curve
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		
		// Calculate bezier curve point
		x := math.Pow(1-t, 3)*start.X + 3*math.Pow(1-t, 2)*t*control1.X + 3*(1-t)*math.Pow(t, 2)*control2.X + math.Pow(t, 3)*end.X
		y := math.Pow(1-t, 3)*start.Y + 3*math.Pow(1-t, 2)*t*control1.Y + 3*(1-t)*math.Pow(t, 2)*control2.Y + math.Pow(t, 3)*end.Y
		
		// Move mouse to position
		page.Mouse.MoveTo(proto.Point{X: x, Y: y})
		
		// Add small random delay between movements
		time.Sleep(RandomDelay(5, 20))
	}
	
	// Add small pause at target to simulate human behavior
	time.Sleep(RandomDelay(50, 200))
}

// TypeWithHumanBehavior simulates human-like typing with occasional typos and corrections
func TypeWithHumanBehavior(element *rod.Element, text string) error {
	// Clear the field first
	element.MustSelectAllText()
	element.MustInput("")
	
	// Type each character with human-like delays and occasional mistakes
	for i, char := range text {
		// Occasionally make a typo (5% chance)
		if rand.Float64() < 0.05 && i > 0 {
			// Type a wrong character
			wrongChar := getRandomWrongChar(char)
			element.MustInput(string(wrongChar))
			
			// Wait a bit
			time.Sleep(RandomDelay(100, 300))
			
			// Backspace to correct
			element.MustInput("\b")
			
			// Wait a bit
			time.Sleep(RandomDelay(50, 150))
		}
		
		// Type the correct character
		element.MustInput(string(char))
		
		// Add human-like delay between keystrokes
		time.Sleep(RandomDelay(50, 200))
		
		// Occasionally pause longer (like thinking)
		if rand.Float64() < 0.1 {
			time.Sleep(RandomDelay(500, 1500))
		}
	}
	
	return nil
}

// getRandomWrongChar returns a random character near the correct one on a QWERTY keyboard
func getRandomWrongChar(correct rune) rune {
	// Simplified implementation - in a real implementation, you would map
	// characters to their nearby keys on a QWERTY keyboard
	nearbyChars := []rune{'q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p', 
						 'a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l',
						 'z', 'x', 'c', 'v', 'b', 'n', 'm'}
	
	// Return a random character that's not the correct one
	for {
		randomChar := nearbyChars[rand.Intn(len(nearbyChars))]
		if randomChar != correct {
			return randomChar
		}
	}
}

// RandomScroll performs random scrolling behavior
func RandomScroll(page *rod.Page) {
	// Get page dimensions
	eval, err := page.Eval(`({width: document.body.scrollWidth, height: document.body.scrollHeight})`)
	if err != nil {
		return
	}
	
	result := eval.Value.Map()
	height := int(result["height"].Num())
	
	// Scroll to a random position
	scrollTo := rand.Intn(height)
	
	// Scroll in small increments to simulate human behavior
	currentPos := 0
	for currentPos < scrollTo {
		increment := rand.Intn(100) + 50 // 50-150 pixels
		if currentPos+increment > scrollTo {
			increment = scrollTo - currentPos
		}
		
		currentPos += increment
		page.Mouse.Scroll(0, float64(-increment), 0)
		
		// Random delay between scrolls
		time.Sleep(RandomDelay(50, 300))
		
		// Occasionally pause longer
		if rand.Float64() < 0.2 {
			time.Sleep(RandomDelay(1000, 3000))
		}
	}
}

// RandomMouseMovement simulates random mouse movements
func RandomMouseMovement(page *rod.Page, width, height int) {
	// Move to a few random positions
	for i := 0; i < rand.Intn(5)+1; i++ {
		x := float64(rand.Intn(width))
		y := float64(rand.Intn(height))
		
		// Move mouse with human-like behavior
		page.Mouse.MoveTo(proto.Point{X: x, Y: y})
		
		// Random delay
		time.Sleep(RandomDelay(100, 1000))
		
		// Occasionally click (20% chance)
		if rand.Float64() < 0.2 {
			page.Mouse.Click(proto.InputMouseButtonLeft, 1)
			time.Sleep(RandomDelay(200, 800))
		}
	}
}

// SimulateIdleBehavior simulates idle human behavior
func SimulateIdleBehavior(page *rod.Page) {
	// Random idle time between 2-10 seconds
	idleTime := RandomDelay(2000, 10000)
	
	// During idle time, occasionally move mouse slightly
	endTime := time.Now().Add(idleTime)
	for time.Now().Before(endTime) {
		// 30% chance to move mouse slightly
		if rand.Float64() < 0.3 {
			// Get current mouse position (simplified)
			x := float64(rand.Intn(100))
			y := float64(rand.Intn(100))
			
			page.Mouse.MoveTo(proto.Point{X: x, Y: y})
		}
		
		// Small delay
		time.Sleep(RandomDelay(500, 1500))
	}
}