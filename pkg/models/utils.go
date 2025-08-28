// List of cards:
// Victory Card
// Victory Points Value
// Cost
//

package models

var X = 1

type GameObject interface {
	// PrintName() string
	// GetVictoryPoints() int
}

func GiveXInstances(x int, g GameObject) []GameObject {
	// Create a slice of GameObject with x instances of the given card
	objects := make([]GameObject, x)
	for i := 0; i < x; i++ {
		objects[i] = g
	}
	return objects
}
