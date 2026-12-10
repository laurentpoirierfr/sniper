package jeu

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

func exercice(t *testing.T, o OptionsStand) *Partie {
	t.Helper()
	cat, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		t.Fatal(err)
	}
	p, err := NouvelExercice(cat, lun, o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// hausseJuste calcule, avec le moteur, la hausse qui place la balle au centre
// d'une cible dans les conditions de la partie.
func hausseJuste(t *testing.T, p *Partie, i int) float64 {
	t.Helper()
	c := p.Cibles[i]
	pt := balistique.PointageVers(p.Oeil, c.Plaque.Centre)
	tir := balistique.Tir{Proj: p.Munition.Projectile(p.Calibre), Arme: p.Arme, Atmo: p.Atmo, AngleSiteDeg: pt.SiteDeg}
	pts, err := balistique.Simuler(tir, c.Distance, c.Distance)
	if err != nil || len(pts) == 0 {
		t.Fatalf("simulation à %.0f m : %v", c.Distance, err)
	}
	return -pts[0].ChuteMrad
}

func TestExerciceCibles(t *testing.T) {
	p := exercice(t, OptionsStand{})
	if len(p.Cibles) != 10 {
		t.Fatalf("%d cibles, 10 attendues", len(p.Cibles))
	}
	for i, c := range p.Cibles {
		if math.Abs(c.Distance-float64(i+1)*100) > 2 {
			t.Errorf("%s à %.1f m", c.Nom, c.Distance)
		}
		for k := 1; k < 200; k++ {
			q := p.Oeil.Add(c.Plaque.Centre.Sub(p.Oeil).Mul(float64(k) / 200))
			if q.Y < p.Relief.Hauteur(q.X, q.Z)+0.3 {
				t.Fatalf("%s cachée par le relief à %d %% du trajet", c.Nom, k/2)
			}
		}
	}
	if p.Calibre.ID != "762x54r" || p.Lunette.ID != "pso1" {
		t.Fatalf("arme par défaut : %s, %s", p.Calibre.ID, p.Lunette.ID)
	}
}

func TestExerciceLongueDistance(t *testing.T) {
	p := exercice(t, OptionsStand{SansVent: true, SansTremblement: true, Calibre: "308win", Lunette: "tactique-525"})
	for _, i := range []int{5, 9} { // 600 et 1 000 m
		p.PositionTambour = 0
		p.TournerHausse(p.Hausse.Clics(hausseJuste(t, p, i)))
		_, e := tirerSur(t, p, i)
		if !e.Touche {
			t.Fatalf("%s manquée avec la hausse calculée : %s", p.Cibles[i].Nom, e.Resume())
		}
	}
}

func TestTambourEnAltitude(t *testing.T) {
	// Repère 10 de la PSO-1 (1 000 m), gradué au niveau de la mer pour la 7N1 :
	// à 2 200 m, la balle passe largement au-dessus de la plaque de 1 000 m.
	p := exercice(t, OptionsStand{SansVent: true, SansTremblement: true})
	p.TournerHausse(1000)
	if p.DistanceTambour() != 1000 {
		t.Fatalf("tambour sur %.0f m", p.DistanceTambour())
	}
	_, e := tirerSur(t, p, 9)
	if e.Touche || !e.Ecart || e.EcartHaut < 1.5 {
		t.Fatalf("la balle devrait passer bien au-dessus : %s", e.Resume())
	}
}

func TestExercicePlaquesSeparees(t *testing.T) {
	// Vues du tireur, deux plaques ne doivent pas se superposer : au moins
	// 8 mrad d'écart en gisement, bien plus que leur taille apparente.
	p := exercice(t, OptionsStand{})
	gisement := func(c Cible) float64 {
		v := c.Plaque.Centre.Sub(p.Oeil)
		return math.Atan2(v.Z, v.X) * 1000
	}
	for i, a := range p.Cibles {
		for _, b := range p.Cibles[i+1:] {
			if e := math.Abs(gisement(a) - gisement(b)); e < 8 {
				t.Errorf("%s et %s à %.1f mrad l'une de l'autre", a.Nom, b.Nom, e)
			}
		}
	}
}
