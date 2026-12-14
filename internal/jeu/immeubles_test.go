package jeu

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

// boiteGLB lit les bornes des positions d'un modèle glTF binaire.
func boiteGLB(t *testing.T, chemin string) (mini, maxi [3]float64) {
	t.Helper()
	b, err := os.ReadFile(chemin)
	if err != nil {
		t.Fatal(err)
	}
	n := binary.LittleEndian.Uint32(b[12:16])
	var doc struct {
		Accessors []struct {
			Min, Max []float64
		}
	}
	if err := json.Unmarshal(b[20:20+n], &doc); err != nil {
		t.Fatal(err)
	}
	a := doc.Accessors[0]
	copy(mini[:], a.Min)
	copy(maxi[:], a.Max)
	return mini, maxi
}

// Les modèles des immeubles ont les dimensions de la table : la balle bute
// sur la boîte qu'on voit. Seuls dépassent les balcons, sur les longs côtés,
// ce qui est posé sur le toit, et les appuis des fenêtres, de quelques
// centimètres (appui, ci-dessous).
func TestModelesImmeubles(t *testing.T) {
	const appui = 0.08
	verifier := func(nom string, ty TypeImmeuble) {
		mini, maxi := boiteGLB(t, "../rendu/modeles/"+nom+".glb")
		lx, lz, h := ty.Longueur, ty.Largeur, ty.Hauteur()
		if mini[0] > -lx/2+0.01 || mini[0] < -lx/2-appui || maxi[0] < lx/2-0.01 || maxi[0] > lx/2+appui {
			t.Errorf("%s : x de %.2f à %.2f, attendu ±%.2f", nom, mini[0], maxi[0], lx/2)
		}
		if mini[2] > -lz/2+0.01 || mini[2] < -lz/2-1.15 || maxi[2] < lz/2-0.01 || maxi[2] > lz/2+1.15 {
			t.Errorf("%s : z de %.2f à %.2f, attendu ±%.2f (+ balcons)", nom, mini[2], maxi[2], lz/2)
		}
		if math.Abs(mini[1]+2) > 0.01 || maxi[1] < h || maxi[1] > h+3 {
			t.Errorf("%s : y de %.2f à %.2f, toit attendu à %.2f", nom, mini[1], maxi[1], h)
		}
	}
	for i, ty := range TypesImmeubles {
		for v := range 2 {
			verifier(fmt.Sprintf("immeuble-%d", 2*i+v+1), ty)
		}
	}
	verifier("tour-1", TourDuTireur)
	// La tour du stand a bien ces dimensions.
	p := ouvrir(t, "tour", OptionsStand{})
	k := p.Blocs[p.Tour]
	if math.Abs(k.Max.X-k.Min.X-TourDuTireur.Longueur) > 1e-9 || math.Abs(k.Max.Z-k.Min.Z-TourDuTireur.Largeur) > 1e-9 ||
		math.Abs(k.Max.Y-k.Min.Y-2-TourDuTireur.Hauteur()) > 1e-9 {
		t.Fatalf("tour du stand %+v", k)
	}
}

// Les modèles importés (blender/importer.py) ont les dimensions de leur
// gabarit, à 5 % près : la balle bute sur la boîte qu'on voit (glTF : x en
// long, z en large, y en haut). Les objets des scripts de blender/col.py
// dépassent encore de leur gabarit (haubans, antennes, mâts…).
func TestModelesObjets(t *testing.T) {
	for _, nom := range []string{"homme", "pickup"} {
		g := Gabarits[nom]
		vus := 0
		for v := 1; v <= 4; v++ {
			chemin := fmt.Sprintf("../rendu/modeles/%s-%d.glb", nom, v)
			if _, err := os.Stat(chemin); err != nil {
				continue
			}
			vus++
			mini, maxi := boiteGLB(t, chemin)
			for k, attendu := range []float64{g.Long, g.Haut, g.Large} {
				if l := maxi[k] - mini[k]; math.Abs(l-attendu) > math.Max(0.05*attendu, 0.03) {
					t.Errorf("%s-%d : %.2f m sur l'axe %d, gabarit %.2f m", nom, v, l, k, attendu)
				}
			}
		}
		if vus == 0 {
			t.Errorf("%s : aucun modèle", nom)
		}
	}
}
