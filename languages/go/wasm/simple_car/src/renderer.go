package main

import "syscall/js"

// ------------------------------------------------------------------------------------------------
type Renderer struct {
	ctx js.Value // keeps a handle to the Graphics2D context
}

// ------------------------------------------------------------------------------------------------
func (r *Renderer) Rect(x, y, w, h float64) {
	r.ctx.Call("fillRect", x, y, w, h)
}

// ------------------------------------------------------------------------------------------------
func (r *Renderer) Pixel(x, y float64) {
	r.ctx.Call("fillRect", x, y, 3, 3)
}

// ------------------------------------------------------------------------------------------------
func (r *Renderer) ClearScreen() {
	r.ctx.Set("fillStyle", "black")
	r.ctx.Call("fillRect", 0, 0, 800, 600)
	r.ctx.Set("fillStyle", "lime")
}
