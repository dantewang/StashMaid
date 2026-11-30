package main

import (
	"log"
	"stashmaid/internal/model"
	"stashmaid/internal/ui"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"
)

func main() {
	state := model.NewDefaultState()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "StashMaid",
			Width:     1280,
			Height:    840,
			MinWidth:  980,
			MinHeight: 680,
			Content: mui.View(func(c *mui.Context) {
				ui.RenderApp(c, state)
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
