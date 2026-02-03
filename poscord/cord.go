package poscord

// Vector is the position of a object
type Vector struct{ X, Y, Z float32 }

// Rotation is needed if a object like a player head is rotatet.
// So we can show this to the other player.
type Rotation struct{ X, Y float32 }

type Position struct {
	V Vector
	R Rotation
}
