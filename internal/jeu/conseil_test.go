package jeu

import "testing"

func TestConseilTouche(t *testing.T) {
	cas := []struct {
		stand, calibre, munition, lunette string
		cible                             int
	}{
		{"vallee", "308win", "", "tactique-525", 5},
		{"vallee", "762x54r", "7n1", "pso1", 5},
		{"montee", "308win", "", "tactique-525", 5},
		{"tour", "762x54r", "7n1", "pso1", 3},
		{"grigori", "22lr", "std", "toz-grigori", 2},
	}
	for _, c := range cas {
		t.Run(c.stand+"/"+c.lunette, func(t *testing.T) {
			// Avec le vent du stand : le conseil en tient compte.
			p := ouvrir(t, c.stand, OptionsStand{Calibre: c.calibre, Munition: c.munition, Lunette: c.lunette, SansTremblement: true})
			if err := p.Viser(c.cible); err != nil {
				t.Fatal(err)
			}
			cs, ok := p.Conseiller()
			if !ok || cs.Cible != c.cible || cs.HorsPlage {
				t.Fatalf("conseil %+v, %v", cs, ok)
			}
			p.Appliquer(cs.Reglage)
			if _, e := tirerSur(t, p, c.cible); !e.Touche {
				t.Fatalf("réglage conseillé %+v : %s", cs.Reglage, e.Resume())
			}
		})
	}
}

func TestCorrectionApresTir(t *testing.T) {
	p := ouvrir(t, "vallee", OptionsStand{Calibre: "308win", Lunette: "tactique-525", SansTremblement: true, SansVent: true})
	i := 6 // 700 m ; 90 clics, beaucoup trop : la balle passe au-dessus
	p.TournerHausse(90)
	if _, e := tirerSur(t, p, i); e.Touche || !e.Ecart || e.EcartHaut < 1 {
		t.Fatalf("premier tir : %s", e.Resume())
	}
	cs, ok := p.Conseiller()
	if !ok || cs.Correction == nil {
		t.Fatal("pas de correction après un tir manqué")
	}
	if cs.Correction.Hausse > 80 || cs.Correction.Hausse < 40 {
		t.Fatalf("correction de hausse trop faible : %+v", cs.Correction)
	}
	p.Appliquer(*cs.Correction)
	if _, e := tirerSur(t, p, i); !e.Touche {
		t.Fatalf("après correction %+v : %s", cs.Correction, e.Resume())
	}
}
