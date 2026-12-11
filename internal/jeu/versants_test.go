package jeu

import (
	"math"
	"testing"
)

// Vallée contre vallée : trois cibles de 1 200 à 1 500 m, visibles, loin
// des hommes ; trois zones de vent. Le conseil, qui ne connaît que le vent
// du poste, fait manquer de côté ; la correction d'après l'impact touche.
func TestVersants(t *testing.T) {
	p := ouvrir(t, "versants", OptionsStand{SansTremblement: true})
	if len(p.Cibles) != 3 || len(p.Zones) != 3 || !p.ConseilPoste || p.Calibre.ID != "338lm" || p.Conditions.Mirage() < 0.3 {
		t.Fatalf("%d cibles, %d zones, conseil %v, %s, mirage %.2f", len(p.Cibles), len(p.Zones), p.ConseilPoste, p.Calibre.ID, p.Conditions.Mirage())
	}
	// Un vent régulier, pour que la correction d'un coup vaille au suivant.
	for k := range p.Zones {
		p.Zones[k].Vent.Rafales, p.Zones[k].Vent.Tournant = 0, 0
	}
	p.Vent = p.Zones[0].Vent
	for i, c := range p.Cibles {
		t.Logf("%s : %.0f m", c.Nom, c.Distance)
		if !c.Materiel() || c.Distance < 1200 || c.Distance > 1500 {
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
				if d := distanceDroite(p.Oeil, c.Plaque.Centre, o.Boite.Centre); d < 4 {
					t.Fatalf("%s à %.1f m de la ligne vers %s", o.Nom, d, c.Nom)
				}
			}
		}
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		imp, _ := tirerSur(t, p, i)
		e := p.Carnet[len(p.Carnet)-1]
		t.Logf("  conseil du poste : passe à %.2f m de côté, %.2f m en hauteur", e.EcartDroite, e.EcartHaut)
		if imp.Cible == i || math.Abs(e.EcartDroite) < c.Plaque.Rayon+0.3 {
			t.Fatalf("%s : le conseil du poste touche, ou passe trop près (%+v)", c.Nom, e)
		}
		cs, _ = p.Conseiller()
		p.Appliquer(*cs.Correction)
		if imp, _ := tirerSur(t, p, i); imp.Cible != i {
			t.Fatalf("%s : la correction manque (%+v)", c.Nom, p.Carnet[len(p.Carnet)-1])
		}
	}
}

// La mission du chapitre 5, sans vent : réussie ; Grigori reconnaît son
// fils au premier objectif.
func TestValleeContreVallee(t *testing.T) {
	p := ouvrir(t, "versants", OptionsStand{Mission: "chapitre5", SansTremblement: true, SansVent: true})
	m := p.Mission
	if len(m.Objectifs) != 3 || len(m.ObjetsInterdits) != 2 {
		t.Fatalf("%d objectifs, %d objets interdits", len(m.Objectifs), len(m.ObjetsInterdits))
	}
	var dites []string
	for i := range p.Cibles {
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		tirerSur(t, p, i)
		for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
			dites = append(dites, r.Texte)
		}
	}
	if m.Etat != Reussie {
		t.Fatalf("état %v, %+v", m.Etat, m.Objectifs)
	}
	trouve := false
	for _, d := range dites {
		trouve = trouve || d == "C'est Youssef. C'est mon fils."
	}
	if !trouve {
		t.Fatalf("pas de révélation : %v", dites)
	}
}
