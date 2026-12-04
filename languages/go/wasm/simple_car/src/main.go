package main

import (
	"math/rand"
	"syscall/js"
	"time"
)

var keys = map[string]bool{}
var objects []GameObject

func main() {
	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", "game")
	ctx := canvas.Call("getContext", "2d")
	renderer := &Renderer{ctx}

	// Setup
	objects = append(objects, &Player{X: 370, Speed: 200})
	for i := 0; i < 50; i++ {
		objects = append(objects, &Particle{
			X: rand.Float64() * 800, Y: rand.Float64() * 500, Life: 2,
		})
	}

	// Keyboard
	doc.Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, args []js.Value) any {
		keys[args[0].Get("key").String()] = true
		return nil
	}))
	doc.Call("addEventListener", "keyup", js.FuncOf(func(_ js.Value, args []js.Value) any {
		keys[args[0].Get("key").String()] = false
		return nil
	}))

	last := time.Now()
	var loop js.Func
	loop = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if dt > 0.05 {
			dt = 0.05
		} // don't jump on tab-switch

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
