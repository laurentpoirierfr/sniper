package rendu

import (
	"math"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/rendu/modeles"
)

// chargerModele charge un modèle embarqué (voir le paquet modeles). raylib
// ne lit les modèles que depuis un fichier : il passe par un fichier
// temporaire. Il renvoie nil si le modèle manque ou ne se lit pas, et le
// jeu dessine alors une forme simple à la place.
func chargerModele(nom string, shader rl.Shader) *rl.Model {
	b, err := modeles.Fichiers.ReadFile(nom)
	if err != nil {
		return nil
	}
	dir, err := os.MkdirTemp("", "volkov")
	if err != nil {
		return nil
	}
	defer func() { _ = os.RemoveAll(dir) }()
	f := filepath.Join(dir, nom)
	if err := os.WriteFile(f, b, 0o600); err != nil {
		return nil
	}
	m := rl.LoadModel(f)
	if m.MeshCount == 0 {
		return nil
	}
	mats := m.GetMaterials()
	for i := range mats {
		mats[i].Shader = shader
	}
	return &m
}

// lesModeles : les modèles chargés pour la session.
type lesModeles struct {
	poste  *rl.Model            // le poste de tir, à l'aplomb de l'œil
	fusils map[string]*rl.Model // par lunette, chargés à la demande
	shader rl.Shader
}

func nouveauxModeles(shader rl.Shader) *lesModeles {
	return &lesModeles{poste: chargerModele("poste.glb", shader), fusils: map[string]*rl.Model{}, shader: shader}
}

// fusilDeLunette : le fusil sur lequel se monte chaque lunette du catalogue.
var fusilDeLunette = map[string]string{
	"pu":           "fusil-mosin.glb",
	"pso1":         "fusil-svd.glb",
	"pso1-1":       "fusil-vss.glb",
	"toz-grigori":  "fusil-toz.glb",
	"tactique-525": "fusil-tactique.glb",
	"m3a":          "fusil-m24.glb",
}

// fusil renvoie le modèle du fusil qui porte la lunette, ou nil.
func (m *lesModeles) fusil(lunette string) *rl.Model {
	if f, ok := m.fusils[lunette]; ok {
		return f
	}
	var f *rl.Model
	if nom, ok := fusilDeLunette[lunette]; ok {
		f = chargerModele(nom, m.shader)
	}
	m.fusils[lunette] = f
	return f
}

func (m *lesModeles) fermer() {
	tous := []*rl.Model{m.poste}
	for _, f := range m.fusils {
		tous = append(tous, f)
	}
	for _, x := range tous {
		if x != nil {
			rl.UnloadModel(*x)
		}
	}
}

// Position du fusil à l'œil nu, dans le repère du tireur (m, rad).
const (
	avantFusil  = 0.25
	basFusil    = -0.06
	droiteFusil = 0.13
	lacetFusil  = 0.06
)

// dessinerFusil dessine le fusil à l'épaule, l'axe de sa lunette dans la
// direction du pointage (tremblement compris). L'origine du modèle est
// l'œil collé à la lunette ; à l'œil nu, le tireur a relevé la tête : le
// fusil est un peu plus bas et à droite, et se voit de trois quarts au lieu
// de n'en montrer que l'oculaire. recul : de 1 au départ du coup à 0 ; le
// fusil part en arrière et se cabre.
func dessinerFusil(f *rl.Model, pt balistique.Pointage, recul float64) {
	if f == nil {
		return
	}
	az := pt.AzimutDeg * math.Pi / 180
	site := (pt.SiteDeg + 4*recul) * math.Pi / 180
	// Le fusil tourné de quelques degrés vers le centre de l'image : le
	// canon file vers la cible et on le voit de côté.
	t := rl.MatrixRotateY(float32(lacetFusil))
	t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(avantFusil-0.05*recul), basFusil, droiteFusil))
	t = rl.MatrixMultiply(t, rl.MatrixRotateZ(float32(site)))
	t = rl.MatrixMultiply(t, rl.MatrixRotateY(float32(-az)))
	t = rl.MatrixMultiply(t, rl.MatrixTranslate(float32(pt.Oeil.X), float32(pt.Oeil.Y), float32(pt.Oeil.Z)))
	m := *f
	m.Transform = t
	rl.DrawModel(m, rl.NewVector3(0, 0, 0), 1, rl.White)
}
