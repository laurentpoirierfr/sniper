package rendu

import (
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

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

// lesModeles : les modèles chargés une fois pour toute la session.
type lesModeles struct {
	poste *rl.Model // le poste de tir, à l'aplomb de l'œil
}

func (m lesModeles) fermer() {
	for _, x := range []*rl.Model{m.poste} {
		if x != nil {
			rl.UnloadModel(*x)
		}
	}
}
