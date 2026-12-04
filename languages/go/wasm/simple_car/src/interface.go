package main

// ------------------------------------------------------------------------------------------------
// Updatable indicates this object can be updated in the tick
type Updatable interface {
	Update(dt float64)
}

// ------------------------------------------------------------------------------------------------
// Drawable indicates this object can be drawn to the canvas
type Drawable interface {
	Draw(b *Renderer)
}

// ------------------------------------------------------------------------------------------------
// GameObject is something that can be updated and drawn
type GameObject interface {
	Updatable
	Drawable
}
