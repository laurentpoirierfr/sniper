package jeu

import (
	"fmt"
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

func ouvrir(t *testing.T, id string, o OptionsStand) *Partie {
	t.Helper()
	cat, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		t.Fatal(err)
	}
	o.Stand = id
	p, err := Ouvrir(cat, lun, o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// cachee dit ce qui cache la plaque i au tireur, ou "" si elle est visible.
func cachee(p *Partie, i int) string {
	c := p.Cibles[i].Plaque.Centre
	for k := 1; k < 400; k++ {
		q := p.Oeil.Add(c.Sub(p.Oeil).Mul(float64(k) / 400))
		if q.Y < p.Relief.Hauteur(q.X, q.Z)+0.3 {
			return fmt.Sprintf("le relief à %d %% du trajet", k/4)
		}
		for _, a := range p.Arbres {
			if q.Y < a.Pied.Y+a.Hauteur && math.Hypot(q.X-a.Pied.X, q.Z-a.Pied.Z) < a.Couronne {
				return "un arbre"
			}
		}
	}
	for _, b := range p.Blocs {
		if _, ok := b.Traverse(p.Oeil, c); ok {
			return "un immeuble"
		}
	}
	return ""
}

func TestStands(t *testing.T) {
	for _, s := range Stands {
		t.Run(s.ID, func(t *testing.T) {
			p := ouvrir(t, s.ID, OptionsStand{})
			if p.Lieu != s.Nom {
				t.Errorf("lieu %q", p.Lieu)
			}
			for i, c := range p.Cibles {
				if c.Materiel() {
					continue // voir TestLacets
				}
				var nominal float64
				if _, err := fmt.Sscanf(c.Nom, "Plaque de %f m", &nominal); err != nil {
					if _, err := fmt.Sscanf(c.Nom, "Toit à %f m", &nominal); err != nil {
						t.Fatal(c.Nom, err)
					}
				}
				if math.Abs(c.Distance-nominal) > 2 {
					t.Errorf("%s à %.1f m en ligne droite", c.Nom, c.Distance)
				}
				if quoi := cachee(p, i); quoi != "" {
					t.Errorf("%s cachée par %s", c.Nom, quoi)
				}
			}
			for _, b := range p.Blocs {
				if b.Contient(p.Oeil) {
					t.Fatal("l'œil du tireur est dans un immeuble")
				}
			}
		})
	}
}

func site(p *Partie, i int) float64 {
	return balistique.PointageVers(p.Oeil, p.Cibles[i].Plaque.Centre).SiteDeg
}

func TestAnglesDeTir(t *testing.T) {
	m := ouvrir(t, "montee", OptionsStand{})
	if a, b := site(m, 0), site(m, len(m.Cibles)-1); a < 9 || a > 16 || b < 26 || b > 34 {
		t.Errorf("versant : %.1f° à %.1f°", a, b)
	}
	d := ouvrir(t, "descente", OptionsStand{})
	if a, b := site(d, 0), site(d, len(d.Cibles)-1); a > -20 || b > -10 || b < -18 {
		t.Errorf("crête : %.1f° à %.1f°", a, b)
	}
	tour := ouvrir(t, "tour", OptionsStand{})
	if a := site(tour, 0); a > -25 {
		t.Errorf("tour : %.1f° vers la plaque de 100 m", a)
	}
	if len(ouvrir(t, "foret", OptionsStand{}).Arbres) < 200 {
		t.Error("forêt clairsemée")
	}
	if len(tour.Blocs) < 15 {
		t.Errorf("ville de %d immeubles", len(tour.Blocs))
	}
}

// Tirer en pente : à distance égale, la pesanteur ne courbe que la
// composante horizontale du trajet ; il faut moins de hausse qu'à plat, à
// peu près dans le rapport du cosinus de l'angle (la règle du tireur).
func TestRegleDuTireurEnPente(t *testing.T) {
	plat := exercice(t, OptionsStand{})
	for _, id := range []string{"montee", "descente"} {
		p := ouvrir(t, id, OptionsStand{})
		i := 5 // 600 m
		h, h0 := hausseJuste(t, p, i), hausseJuste(t, plat, i)
		cos := math.Cos(site(p, i) * math.Pi / 180)
		if h >= h0*0.99 || math.Abs(h/h0-cos) > 0.05 {
			t.Errorf("%s : %.2f mrad à %.0f m sous %.1f°, %.2f à plat (cos = %.3f)", id, h, p.Cibles[i].Distance, site(p, i), h0, cos)
		}
	}
}

func tirerVers(t *testing.T, p *Partie, but balistique.Vec3) Impact {
	t.Helper()
	pt := balistique.PointageVers(p.Oeil, but)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	if !p.Tirer() {
		t.Fatal("tir refusé")
	}
	for range 600 {
		if imp, ok := p.Avancer(1.0/60, 1); ok {
			return imp
		}
	}
	t.Fatal("pas d'impact")
	return Impact{}
}

func TestObstaclesArretentLaBalle(t *testing.T) {
	f := ouvrir(t, "foret", OptionsStand{SansVent: true, SansTremblement: true})
	// Le tronc le plus proche devant le tireur.
	var a = f.Arbres[0]
	best := math.Inf(1)
	for _, b := range f.Arbres {
		if d := b.Pied.X - f.Oeil.X; d > 20 && d < best && math.Abs(b.Pied.Z) < d {
			a, best = b, d
		}
	}
	imp := tirerVers(t, f, a.Pied.Add(balistique.Vec3{Y: 1.5}))
	if imp.Cible >= 0 || math.Hypot(imp.Pos.X-a.Pied.X, imp.Pos.Z-a.Pied.Z) > a.Rayon+0.05 {
		t.Fatalf("balle arrêtée en %+v, tronc en %+v", imp.Pos, a.Pied)
	}

	v := ouvrir(t, "tour", OptionsStand{SansVent: true, SansTremblement: true})
	// Le plus proche des immeubles devant le tireur, à plus de 80 m : plus
	// près, du haut de la tour, il faudrait tirer si bas que la balle
	// frapperait le bord du toit. Un autre immeuble peut le cacher : la
	// balle doit s'arrêter sur un immeuble, quel qu'il soit.
	var k monde.Bloc
	best = math.Inf(1)
	for i, b := range v.Blocs {
		c := b.Min.Add(b.Max).Mul(0.5)
		if d := math.Hypot(c.X-v.Oeil.X, c.Z-v.Oeil.Z); i != v.Tour && c.X > v.Oeil.X && d > 80 && d < best {
			k, best = b, d
		}
	}
	mur := balistique.Vec3{X: (k.Min.X + k.Max.X) / 2, Y: k.Max.Y - 1, Z: (k.Min.Z + k.Max.Z) / 2}
	imp = tirerVers(t, v, mur)
	surUnImmeuble := false
	for i, b := range v.Blocs {
		if i != v.Tour && (b.Contient(imp.Pos.Add(imp.Pos.Sub(v.Oeil).Mul(0.001))) || proche(b, imp.Pos)) {
			surUnImmeuble = true
		}
	}
	if imp.Cible >= 0 || !surUnImmeuble {
		t.Fatalf("balle arrêtée en %+v, visée sur l'immeuble %+v", imp.Pos, k)
	}
}

func TestRocherArreteLaBalle(t *testing.T) {
	p := ouvrir(t, "vallee", OptionsStand{SansVent: true, SansTremblement: true})
	// Le plus proche des gros rochers devant le tireur.
	var r monde.Rocher
	best := math.Inf(1)
	for _, x := range p.Rochers {
		if d := x.Centre.X - p.Oeil.X; x.Rayon > 1.2 && d > 25 && d < best && math.Abs(x.Centre.Z-p.Oeil.Z) < d/2 {
			r, best = x, d
		}
	}
	if math.IsInf(best, 1) {
		t.Fatal("pas de gros rocher devant le tireur")
	}
	imp := tirerVers(t, p, r.Centre.Add(balistique.Vec3{Y: r.Rayon * r.Aplat * 0.4}))
	q := imp.Pos.Sub(r.Centre)
	n := math.Sqrt(q.X*q.X/(r.Rayon*r.Rayon) + q.Y*q.Y/(r.Rayon*r.Aplat*r.Rayon*r.Aplat) + q.Z*q.Z/(r.Rayon*r.Rayon))
	if imp.Cible >= 0 || math.Abs(n-1) > 0.05 {
		t.Fatalf("balle arrêtée en %+v (%.2f du rocher), rocher %+v", imp.Pos, n, r)
	}
}

func proche(k interface{ Contient(balistique.Vec3) bool }, p balistique.Vec3) bool {
	for _, d := range []balistique.Vec3{{X: 0.05}, {X: -0.05}, {Y: 0.05}, {Y: -0.05}, {Z: 0.05}, {Z: -0.05}} {
		if k.Contient(p.Add(d)) {
			return true
		}
	}
	return false
}
