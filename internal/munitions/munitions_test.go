package munitions

import (
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

func TestCatalogueComplet(t *testing.T) {
	c, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Calibres) < 14 {
		t.Fatalf("seulement %d calibres", len(c.Calibres))
	}
	for _, cal := range c.Calibres {
		if cal.Histoire == "" {
			t.Errorf("%s : histoire du calibre manquante", cal.ID)
		}
		for _, m := range cal.Munitions {
			a := balistique.Arme{HauteurLunetteM: 0.05, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
			pts, err := balistique.Simuler(balistique.Tir{Proj: m.Projectile(&cal), Arme: a, Atmo: a.AtmoZero}, 50, 300)
			if err != nil || len(pts) < 2 {
				t.Errorf("%s / %s : %v (%d points)", cal.ID, m.ID, err, len(pts))
			}
		}
	}
	if _, m, err := c.Trouver("308win", ""); err != nil || m.ID != "175" {
		t.Fatal("munition par défaut de la .308 : 175 gr attendue")
	}
}

// Chaque calibre a son pas de rayure, et ses munitions sont stables.
func TestPasRayure(t *testing.T) {
	cat, err := Charger()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cat.Calibres {
		if _, ok := pasRayure[c.ID]; !ok {
			t.Errorf("%s : pas de rayure inconnu", c.ID)
		}
		for _, m := range c.Munitions {
			sg := c.Stabilite(&m, balistique.Standard())
			t.Logf("%s %s : stabilité %.2f", c.ID, m.ID, sg)
			if sg < 1 {
				t.Errorf("%s %s : stabilité %.2f", c.ID, m.ID, sg)
			}
		}
	}
}
