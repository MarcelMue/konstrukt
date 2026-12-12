package color

import (
	"math/rand"
	"time"
)

// Random returns a random color from the color palette.
func Random() string {
	return Randomize(1, time.Now().UnixNano())[0]
}

// Randomize returns count colors using an independent, reproducible source.
func Randomize(count int, seed int64) []string {
	random := rand.New(rand.NewSource(seed))
	colors := make([]string, count)
	for i := range colors {
		colors[i] = colorPalette[random.Intn(len(colorPalette))]
	}
	return colors
}
