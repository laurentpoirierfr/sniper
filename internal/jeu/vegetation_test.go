package jeu

import (
	"math"
	"testing"
)

// Chaque stand a sa végétation, toujours la même, et rien de ce qui dépasse
// du sol ne pousse sur une ligne de visée, dans un rocher ou un immeuble.
func TestPlantes(t *testing.T) {
	for _, s := range Stands {
		p := ouvrir(t, s.ID, OptionsStand{})
		if len(p.Plantes) < 300 {
			t.Errorf("%s : %d plantes", s.ID, len(p.Plantes))
		}
		if q := ouvrir(t, s.ID, OptionsStand{}); len(q.Plantes) != len(p.Plantes) || q.Plantes[0] != p.Plantes[0] {
			t.Errorf("%s : la végétation change d'une partie à l'autre", s.ID)
		}
		especes := map[Espece]int{}
		for _, pl := range p.Plantes {
			especes[pl.Espece]++
			x, z := pl.Pied.X, pl.Pied.Z
			if math.Abs(pl.Pied.Y-p.Relief.Hauteur(x, z)) > 1e-9 {
				t.Fatalf("%s : %+v hors du sol", s.ID, pl)
			}
			if (pl.Espece == Buisson || pl.Espece == Genevrier) && p.degage(x, z) < pl.Hauteur()+2 {
				t.Fatalf("%s : %+v sur une ligne de visée (%.1f m)", s.ID, pl, p.degage(x, z))
			}
			for _, b := range p.Blocs {
				if x > b.Min.X && x < b.Max.X && z > b.Min.Z && z < b.Max.Z {
					t.Fatalf("%s : %+v dans un immeuble", s.ID, pl)
				}
			}
			for _, r := range p.Rochers {
				if math.Hypot(r.Centre.X-x, r.Centre.Z-z) < r.Rayon {
					t.Fatalf("%s : %+v dans un rocher", s.ID, pl)
				}
			}
		}
		if especes[Touffe] == 0 || especes[Buisson] == 0 || especes[Cailloux] == 0 {
			t.Errorf("%s : %v", s.ID, especes)
		}
		t.Logf("%s (%s) : %v", s.ID, p.Paysage, especes)
	}
}
