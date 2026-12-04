package main

import "math/rand"

// ------------------------------------------------------------------------------------------------
// Particle keeps track of the X,Y position of a particle.
type Particle struct {
	X, Y float64
}

// ------------------------------------------------------------------------------------------------
// Update makes the particle appear to be traveling downwards and gives it a new X and Y position
// when it disappears off the screen.
func (p *Particle) Update(dt float64) {
	p.Y += 60 * dt
	if p.Y > 600 { // respawn
		p.X = rand.Float64() * 800
		p.Y = 0
	}
}

// ------------------------------------------------------------------------------------------------
// Draw renders the particle onto the canvas.
func (p *Particle) Draw(r *Renderer) {
	r.Pixel(p.X, p.Y)
}
