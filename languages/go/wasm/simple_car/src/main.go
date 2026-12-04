package main

import (
	"math/rand"
	"syscall/js"
	"time"
)

// ------------------------------------------------------------------------------------------------
const (
	particleCount = 50
)

// ------------------------------------------------------------------------------------------------
// To keep things simple, we keep a global map of the keys pressed and of our game objects. These
// objects can be the player avatar or a particle, doesn't matter. They both satisfy the interface
// test for GameObject so they fit.
var keys = map[string]bool{}
var objects []GameObject

// ------------------------------------------------------------------------------------------------
// initDocumentAndRenderer creates a handle to the document and initialises our Renderer.
func initDocumentAndRenderer() (js.Value, *Renderer) {
	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", "game")
	ctx := canvas.Call("getContext", "2d")
	renderer := &Renderer{ctx}

	return doc, renderer
}

// ------------------------------------------------------------------------------------------------
// setupGameObjects creates our Player object and then the particles.
func setupGameObjects() {
	objects = append(objects, &Player{X: 370, Speed: 200})

	for _ = range particleCount {
		objects = append(objects, &Particle{
			X: rand.Float64() * 800, Y: rand.Float64() * 500,
		})
	}
}

// ------------------------------------------------------------------------------------------------
// setupEventListeners registers event listeners for keydown and keyup events. We then use the
// key argument as the index in the map of keys. Bit crude but ok for something this small.
func setupEventListeners(doc js.Value) {
	doc.Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, args []js.Value) any {
		keys[args[0].Get("key").String()] = true
		return nil
	}))

	doc.Call("addEventListener", "keyup", js.FuncOf(func(_ js.Value, args []js.Value) any {
		keys[args[0].Get("key").String()] = false
		return nil
	}))
}

// ------------------------------------------------------------------------------------------------
// main ties everything together.
//
// First we create a handle to the document and initialise the Renderer. After that, we set up
// the game objects (player and particles) and register our event listeners.
//
// With that in place, we start tracking our last update time, so that we can have smooth and
// consistent updates, despite timing difference between each frame. This could be because of
// tab switching or some background process consuming more resources. We don't know, so we clamp
// delta time to 0.05, just in-case there was a big spike. This way we don't have a sudden jump in
// a value out of the blue.
//
// And finally we set up a function called loop that we use to clear the screen, update and then
// render our game objects on each requestAnimationFrame callback.
//
// The only tricky thing to remember is the `select {}` at the end, to keep Go from exiting the
// main function and terminating our program!
func main() {
	doc, renderer := initDocumentAndRenderer()

	setupGameObjects()
	setupEventListeners(doc)

	last := time.Now()
	var loop js.Func
	loop = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.05 {
			dt = 0.05
		} // clamp to 0.05 to prevent jarring speed-ups on tab switching etc.

		renderer.ClearScreen()

		for _, o := range objects {
			o.Update(dt)
		}
		for _, o := range objects {
			o.Draw(renderer)
		}

		js.Global().Call("requestAnimationFrame", loop)
		return nil
	})
	js.Global().Call("requestAnimationFrame", loop)

	select {} // keep Go alive
}
