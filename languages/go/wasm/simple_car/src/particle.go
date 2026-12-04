package main

import "math/rand"

// ------------------------------------------------------------------------------------------------
type Particle struct{ X, Y, Life float64 }

// ------------------------------------------------------------------------------------------------
func (p *Particle) Update(dt float64) {
	p.Y -= 60 * dt
	p.Life -= dt
	if p.Life <= 0 { // respawn
		p.X = rand.Float64() * 800
		p.Y = 500
		p.Life = 2
	}
}

// ------------------------------------------------------------------------------------------------
func (p *Particle) Draw(b *Renderer) { b.Pixel(p.X, p.Y) }
