package main

import (
	"math/rand"
	"syscall/js"
	"time"
	"game1/game"
)

var (
	gameInstance *game.Game
	renderer     *game.Renderer
	lastTime     float64
	canvasWidth  float64 = 800
	canvasHeight float64 = 600
)

func main() {
	rand.Seed(time.Now().UnixNano())
	
	gameInstance = game.NewGame(canvasWidth, canvasHeight)
	renderer = game.NewRenderer(canvasWidth, canvasHeight)
	
	js.Global().Set("startGame", js.FuncOf(startGame))
	js.Global().Set("updateGame", js.FuncOf(updateGame))
	js.Global().Set("handleClick", js.FuncOf(handleClick))
	js.Global().Set("handleKeydown", js.FuncOf(handleKeydown))
	
	js.Global().Call("initComplete")
	
	select {}
}

func startGame(this js.Value, args []js.Value) interface{} {
	gameInstance.Start()
	lastTime = js.Global().Get("performance").Call("now").Float()
	return nil
}

func updateGame(this js.Value, args []js.Value) interface{} {
	if gameInstance.State != game.StatePlaying {
		return nil
	}
	
	currentTime := js.Global().Get("performance").Call("now").Float()
	dt := (currentTime - lastTime) / 1000
	lastTime = currentTime
	
	if dt > 0.1 {
		dt = 0.1
	}
	
	gameInstance.Update(dt)
	renderer.Render(gameInstance)
	
	return nil
}

func handleClick(this js.Value, args []js.Value) interface{} {
	if len(args) < 2 {
		return nil
	}
	
	x := args[0].Float()
	y := args[1].Float()
	
	if gameInstance.State == game.StateMenu {
		gameInstance.Start()
		lastTime = js.Global().Get("performance").Call("now").Float()
		return nil
	}
	
	gameInstance.ClickX = x
	gameInstance.ClickY = y
	gameInstance.Clicking = true
	
	return nil
}

func handleKeydown(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return nil
	}
	
	key := args[0].String()
	
	if key == "Escape" || key == "p" {
		if gameInstance.State == game.StatePlaying {
			gameInstance.Pause()
		} else if gameInstance.State == game.StatePaused {
			gameInstance.Resume()
		}
	}
	
	return nil
}
