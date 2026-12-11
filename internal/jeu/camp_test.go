package jeu

import (
	"math"
	"strings"
	"testing"
)

// Le camp, de nuit : trois cibles de 150 à 270 m, visibles, loin des
// gardes ; la balle de la VSS tombe de plus de 1,5 m ; le réglage
// conseillé touche, et le projecteur touché s'éteint.
func TestCamp(t *testing.T) {
	p := ouvrir(t, "camp", OptionsStand{SansTremblement: true, SansVent: true})
	if len(p.Cibles) != 3 || !p.Conditions.Nuit || p.Calibre.ID != "9x39" || len(p.Lumieres) != 4 {
		t.Fatalf("%d cibles, nuit %v, %s, %d lumières", len(p.Cibles), p.Conditions.Nuit, p.Calibre.ID, len(p.Lumieres))
	}
	for i, c := range p.Cibles {
		t.Logf("%s : %.0f m", c.Nom, c.Distance)
		if !c.Materiel() || c.Distance < 150 || c.Distance > 270 {
			t.Fatalf("%s : %.0f m", c.Nom, c.Distance)
		}
		for k := 1; k < 100; k++ {
			q := p.Oeil.Add(c.Plaque.Centre.Sub(p.Oeil).Mul(float64(k) / 100))
			if q.Y < p.Relief.Hauteur(q.X, q.Z)+0.1 {
				t.Fatalf("%s cachée par le relief à %d %%", c.Nom, k)
			}
		}
		for j, o := range p.Objets {
			if j == c.Objet {
				continue
			}
			if _, ok := o.Boite.Traverse(p.Oeil, c.Plaque.Centre); ok {
				t.Fatalf("%s cachée par %s", c.Nom, o.Nom)
			}
			if o.Modele == "homme" {
				if d := distanceDroite(p.Oeil, c.Plaque.Centre, o.Boite.Centre); d < 3 {
					t.Fatalf("un garde à %.1f m de la ligne vers %s", d, c.Nom)
				}
			}
		}
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		if chute := math.Tan(cs.HausseMrad/1000) * c.Distance; c.Distance > 200 && chute < 1.5 {
			t.Fatalf("%s : la balle ne tombe que de %.2f m", c.Nom, chute)
		}
		p.Appliquer(cs.Reglage)
		if imp, _ := tirerSur(t, p, i); imp.Cible != i {
			t.Fatalf("%s manquée (%+v)", c.Nom, p.Carnet[len(p.Carnet)-1])
		}
	}
	for _, l := range p.Lumieres {
		if p.Allumee(l) != (l.Objet < 0) {
			t.Fatalf("lumière %+v : allumée %v", l, p.Allumee(l))
		}
	}
}

// La mission du chapitre 4 : réussie avec le réglage conseillé ; une
// balle qui tombe près du feu la fait échouer.
func TestNuitSansLune(t *testing.T) {
	p := ouvrir(t, "camp", OptionsStand{Mission: "chapitre4", SansTremblement: true, SansVent: true})
	m := p.Mission
	if len(m.Objectifs) != 3 || len(m.ObjetsInterdits) != 3 || len(m.Calme) != 1 {
		t.Fatalf("%d objectifs, %d objets interdits, %d zones calmes", len(m.Objectifs), len(m.ObjetsInterdits), len(m.Calme))
	}
	for i := range p.Cibles {
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		tirerSur(t, p, i)
	}
	if m.Etat != Reussie {
		t.Fatalf("état %v, %+v", m.Etat, m.Objectifs)
	}

	// Un coup trop court vers la radio, près du feu.
	p = ouvrir(t, "camp", OptionsStand{Mission: "chapitre4", SansTremblement: true, SansVent: true})
	m = p.Mission
	f, _ := p.feuDuCamp()
	m.impact(-1, -1, -1, f.Add(vec{X: -2}))
	if m.Etat != Echouee || !strings.Contains(m.Raison, "gardes") {
		t.Fatalf("état %v, %q", m.Etat, m.Raison)
	}
}
