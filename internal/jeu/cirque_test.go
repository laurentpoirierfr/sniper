package jeu

import (
	"math"
	"strings"
	"testing"
)

// Le cirque du col : trois cibles de matériel au-dessus de l'horizon,
// visibles, loin de la ligne du gardien. La table de Lina fait tirer haut,
// plus haut que la cible ; la correction d'après l'impact, puis le réglage
// exact, touchent.
func TestCirque(t *testing.T) {
	p := ouvrir(t, "cirque", OptionsStand{SansTremblement: true, SansVent: true})
	if len(p.Cibles) != 3 || !p.TableMer || p.Calibre.ID != "308win" {
		t.Fatalf("%d cibles, table %v, %s", len(p.Cibles), p.TableMer, p.Calibre.ID)
	}
	for i, c := range p.Cibles {
		site := math.Asin((c.Plaque.Centre.Y - p.Oeil.Y) / c.Distance)
		t.Logf("%s : %.0f m, %.1f°", c.Nom, c.Distance, site*180/math.Pi)
		if !c.Materiel() || c.Distance < 330 || c.Distance > 700 || site < 0.3 {
			t.Fatalf("%s : %.0f m, site %.2f rad", c.Nom, c.Distance, site)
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
					t.Fatalf("le gardien à %.1f m de la ligne vers %s", d, c.Nom)
				}
			}
		}

		// La table : le coup passe haut, au-dessus de la cible.
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		table, _ := p.Conseiller()
		p.Appliquer(table.Reglage)
		imp, _ := tirerSur(t, p, i)
		e := p.Carnet[len(p.Carnet)-1]
		t.Logf("  table : %.1f mrad, passe %.2f m haut", table.HausseMrad, e.EcartHaut)
		if imp.Cible == i || !e.Ecart || e.EcartHaut < c.Plaque.Rayon+0.1 {
			t.Fatalf("%s : la table touche, ou passe trop près (%+v)", c.Nom, e)
		}
		// La correction d'après l'impact ramène la balle sur la cible.
		cs, _ := p.Conseiller()
		if cs.Correction == nil {
			t.Fatal("pas de correction")
		}
		p.Appliquer(*cs.Correction)
		if imp, _ := tirerSur(t, p, i); imp.Cible != i {
			t.Fatalf("%s : la correction manque (%+v)", c.Nom, p.Carnet[len(p.Carnet)-1])
		}
	}
}

// La mission du chapitre 3 : le premier coup, à la table, passe haut et
// Grigori le dit ; il est blessé au premier objectif ; trois objectifs
// atteints, c'est réussi.
func TestAirMince(t *testing.T) {
	p := ouvrir(t, "cirque", OptionsStand{Mission: "chapitre3", SansTremblement: true, SansVent: true})
	m := p.Mission
	if len(m.Objectifs) != 3 || len(m.ObjetsInterdits) != 1 {
		t.Fatalf("%d objectifs, %d objets interdits", len(m.Objectifs), len(m.ObjetsInterdits))
	}
	var dites []string
	lire := func() {
		for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
			dites = append(dites, r.Texte)
		}
	}
	for i := range p.Cibles {
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		tirerSur(t, p, i)
		cs, _ = p.Conseiller()
		p.Appliquer(*cs.Correction)
		tirerSur(t, p, i)
		lire()
	}
	if m.Etat != Reussie || m.Coups != 6 {
		t.Fatalf("état %v après %d coups, %+v", m.Etat, m.Coups, m.Objectifs)
	}
	tout := strings.Join(dites, "|")
	for _, attendu := range []string{"Haut. Ta table", "Le bras. Ce n'est rien.", "Prends le carnet."} {
		if !strings.Contains(tout, attendu) {
			t.Fatalf("%q n'a pas été dit : %v", attendu, dites)
		}
	}
}
