package jeu

import "testing"

// Le stand de la tour : six plaques sur les toits, de 150 à 700 m, chacune
// posée sur son toit, visible du poste, plus bas que l'œil ; le conseil y
// touche.
func TestToits(t *testing.T) {
	p := ouvrir(t, "tour", OptionsStand{SansTremblement: true, SansVent: true})
	sol := 0
	var toits []int
	for i, c := range p.Cibles {
		if c.Pied.Y > p.Relief.Hauteur(c.Pied.X, c.Pied.Z)+1 {
			toits = append(toits, i)
		} else {
			sol++
		}
	}
	if sol != 8 || len(toits) != 6 {
		t.Fatalf("%d plaques au sol, %d sur les toits", sol, len(toits))
	}
	hauteurs := map[float64]bool{}
	for k, i := range toits {
		c := p.Cibles[i]
		voulue := []float64{150, 250, 350, 450, 550, 700}[k]
		site := (c.Plaque.Centre.Y - p.Oeil.Y) / c.Distance
		t.Logf("%s : %.1f m au-dessus du sol, site %.1f %%", c.Nom, c.Pied.Y-p.Relief.Hauteur(c.Pied.X, c.Pied.Z), 100*site)
		if c.Distance < voulue-60 || c.Distance > voulue+60 || site >= 0 {
			t.Fatalf("%s : %.0f m pour %.0f, site %.3f", c.Nom, c.Distance, voulue, site)
		}
		if q := cachee(p, i); q != "" {
			t.Fatalf("%s cachée par %s", c.Nom, q)
		}
		// Posée sur un immeuble : son pied est sur le toit d'un bloc.
		sur := false
		for j, b := range p.Blocs {
			if j != p.Tour && c.Pied.X > b.Min.X && c.Pied.X < b.Max.X && c.Pied.Z > b.Min.Z && c.Pied.Z < b.Max.Z && c.Pied.Y == b.Max.Y {
				sur = true
				hauteurs[b.Max.Y-b.Min.Y] = true
			}
		}
		if !sur {
			t.Fatalf("%s ne repose sur aucun toit", c.Nom)
		}
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		if imp, _ := tirerSur(t, p, i); imp.Cible != i {
			t.Fatalf("%s : manquée (%+v)", c.Nom, p.Carnet[len(p.Carnet)-1])
		}
	}
	if len(hauteurs) < 3 {
		t.Fatalf("les toits n'ont que %d hauteurs différentes", len(hauteurs))
	}
}
