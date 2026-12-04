# Simple Car

Just a really basic, simple little Car-style demo in vanilla Go.

## html/index.html

We need a host file for the HTML and JavaScript components needed to load the Web Assembly binary that Go builds for us. Nothing fancy, just a few basic HTML elements, and the `wasm_exec.js` script that Go kindly provides. This script is what handles the loading and bridging of the wasm binary by providing everything it needs to be able to run. We provide a canvas that our application will draw to and instantiate the wasm binary object. Once that's one, it gets initialised and we're off to the races! All our game logic sits in Go. Pretty neat, I think.

## src/.

We have a couple of source files:

- [interface.go](#interfacego): Stores our interfaces that we use to give game entities properties
- [main.go](#maingo): Pulls everything together
- [particle.go](#particlego): Handles particle-related logic
- [player.go](#playergo): Handles player-related logic
- [renderer.go](#renderergo): Handles our draw calls, which renders to the HTML canvas

## interface.go

We have three interfaces:

- Updatable: Can be updated, so it has an `Update` function
- Drawable: Can be rendered, so it has a `Draw` function
- GameObject: Can both be updated and rendered, so it has both functions

## main.go

The main function pulls everything together.

## particle.go

All the particle-related logic is handled here.

## player.go

All the player-related logic lives here.

## renderer.go

We initialise this struct with a handle that stores the Context2D of our target canvas. Once we have this handle, we can make calls to the JavaScript side to give it draw instructions.
