package jeu

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Le stand de la route en lacets : trois cibles de matériel, de 300 à
// 550 m, toutes sous l'horizon et visibles ; les lignes de visée ne
// frôlent ni un homme ni un camion ; chaque cible se touche avec le
// réglage conseillé, et l'impact dit quel objet a été touché.
func TestLacets(t *testing.T) {
	p := ouvrir(t, "lacets", OptionsStand{SansTremblement: true, SansVent: true})
	if len(p.Cibles) != 3 || len(p.Route) < 2 {
		t.Fatalf("%d cibles, %d points de route", len(p.Cibles), len(p.Route))
	}
	for i, c := range p.Cibles {
		site := math.Asin((c.Plaque.Centre.Y - p.Oeil.Y) / c.Distance)
		t.Logf("%s : %.0f m, %.1f°", c.Nom, c.Distance, site*180/math.Pi)
		if !c.Materiel() || c.Distance < 280 || c.Distance > 600 || site > -0.2 {
			t.Fatalf("%s : %.0f m, site %.2f rad", c.Nom, c.Distance, site)
		}
		// Rien entre l'œil et la cible : ni le sol, ni un autre objet.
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
			// Les hommes et les camions restent à plus de 5 m de la ligne de visée.
			if o.Modele == "homme" || o.Modele == "camion" {
				if d := distanceDroite(p.Oeil, c.Plaque.Centre, o.Boite.Centre); d < 5 {
					t.Fatalf("%s à %.1f m de la ligne vers %s", o.Nom, d, c.Nom)
				}
			}
		}
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, ok := p.Conseiller()
		if !ok {
			t.Fatal("pas de conseil")
		}
		p.Appliquer(cs.Reglage)
		imp, _ := tirerTenu(t, p, i, &cs)
		if imp.Cible != i || imp.Objet != c.Objet || p.Objets[c.Objet].Touches != 1 {
			t.Fatalf("%s : impact %+v", c.Nom, imp)
		}
	}
}

// distanceDroite : la distance de q à la droite (a, b).
func distanceDroite(a, b, q balistique.Vec3) float64 {
	u := b.Sub(a)
	u = u.Mul(1 / u.Norme())
	v := q.Sub(a)
	return v.Sub(u.Mul(v.Dot(u))).Norme()
}
