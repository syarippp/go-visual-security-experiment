package main

import (
	"image/color"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

type Game struct {
	frame int
	x     float64
}

func (g *Game) Update() error {
	g.frame++
	g.x += 5
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	//background
	screen.Fill(color.Black)

	//teks isi

	text.Draw(screen, "Halo, apa kabar?", basicfont.Face7x13, 300, 300, color.White)

	//noise teks
	for i := 0; i < 2000; i++ {
		x := rand.Intn(800)
		y := rand.Intn(600)

		screen.Set(x, y, color.RGBA{
			R: uint8(rand.Intn(255)),
			G: uint8(rand.Intn(255)),
			B: uint8(rand.Intn(255)),
			A: 255,
		})
	}
}

func (g *Game) Layout(w, h int) (int, int) {
	return 800, 600
}

func main() {
	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Test Ebitengine")

	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
