package main

import "syscall/js"

// In the browser there are no files. The page keeps the number: the two
// functions are in web/index.html.

func loadBest() int { return js.Global().Call("loadBest").Int() }

func saveBest(score int) { js.Global().Call("saveBest", score) }
