package main

import "syscall/js"

// ------------------------------------------------------------------------------------------------
// Renderer just makes it easier to issue graphics commands. We keep a Context2D handle to use
// to issue the usual canvas graphics commands.
type Renderer struct {
	ctx js.Value // keeps a handle to the Graphics2D context
}

// ------------------------------------------------------------------------------------------------
func (r *Renderer) Rect(x, y, w, h float64) {
	r.ctx.Call("fillRect", x, y, w, h)
}

// ------------------------------------------------------------------------------------------------
// Pixel cheats a little bit, in that it actually renders a 3x3 pixel rectangle. The HTML Canvas
// does not expose an actual PutPixel function, but that's alright, a single pixel is too small
// for what we want to do anyway.
func (r *Renderer) Pixel(x, y float64) {
	r.ctx.Call("fillRect", x, y, 3, 3)
}

// ------------------------------------------------------------------------------------------------
// ClearScreen clears the entire drawing canvas, then sets the render colour back to the demo
// default, and everything else just uses it.
func (r *Renderer) ClearScreen() {
	r.ctx.Set("fillStyle", "black")
	r.ctx.Call("fillRect", 0, 0, 800, 600)
	r.ctx.Set("fillStyle", "lime")
}
