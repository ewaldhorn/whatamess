package main

// ------------------------------------------------------------------------------------------------
// These values never change, they work well as constants
const (
	playerSpeed  = 200.0
	playerMinX   = 0.0
	playerMaxX   = 770.0
	playerY      = 540.0
	playerWidth  = 30.0
	playerHeight = 60.0
)

// ------------------------------------------------------------------------------------------------
// Player has a constant Y so we don't bother tracking it, we just need to know their X position
// to make this example work.
type Player struct {
	X float64
}

// ------------------------------------------------------------------------------------------------
// Update controls player movement. The player can only move left or right, and only until the edges
// of the screen and not beyond. We account for delta-time (dt) so that dropped frames don't lead
// to dropped movement.
func (p *Player) Update(dt float64) {
	var dx float64

	if keys["ArrowLeft"] {
		dx -= playerSpeed * dt
	}

	if keys["ArrowRight"] {
		dx += playerSpeed * dt
	}

	p.X = min(max(p.X+dx, playerMinX), playerMaxX)
}

// ------------------------------------------------------------------------------------------------
// Draw renders the rectangle representing the player to the screen. The only variable here is
// the X position which the player controls via the arrow keys.
func (p *Player) Draw(r *Renderer) {
	r.Rect(p.X, playerY, playerWidth, playerHeight)
}
