package rendu

import (
	_ "embed"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// L'icône du jeu, dessinée par cmd/icone : la couverture du carnet et la vue
// d'une lunette.
//
//go:embed icone.png
var icone []byte

// poserIcone donne son icône à la fenêtre, pour la barre des tâches.
func poserIcone() {
	img := rl.LoadImageFromMemory(".png", icone, int32(len(icone)))
	if img.Data == nil {
		return
	}
	rl.SetWindowIcon(*img)
	rl.UnloadImage(img)
}
