package jeu

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

func stand(t *testing.T, o OptionsStand) *Partie {
	t.Helper()
	cat, err := munitions.Charger()
	if err != nil {
		t.Fatal(err)
	}
	lun, err := optiques.Charger()
	if err != nil {
		t.Fatal(err)
	}
	p, err := NouveauStand(cat, lun, o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// tirerSur vise le centre d'une cible, tire et attend l'impact.
func tirerSur(t *testing.T, p *Partie, i int) (Impact, Entree) {
	t.Helper()
	return tirerTenu(t, p, i, nil)
}

// tirerTenu tire sur la plaque i en tenant compte, si cs est donné, de ce
// que le réglage arrondi de la lunette n'a pas pu prendre (un quart de
// repère du tambour, un clic de dérive) : le tireur vise d'autant à côté,
// avec le réticule.
func tirerTenu(t *testing.T, p *Partie, i int, cs *Conseil) (Impact, Entree) {
	t.Helper()
	pt := balistique.PointageVers(p.Oeil, p.Cibles[i].Plaque.Centre)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	if cs != nil {
		const deg = 180 / math.Pi / 1000
		p.SiteDeg += (cs.hausse - p.ElevationMrad()) * deg
		p.AzimutDeg += (cs.deriv - p.DeriveMrad()) * deg
	}
	if !p.Tirer() {
		t.Fatal("tir refusé")
	}
	for range 600 {
		if imp, ok := p.Avancer(1.0/60, 1); ok {
			return imp, p.Carnet[len(p.Carnet)-1]
		}
	}
	t.Fatal("pas d'impact")
	return Impact{}, Entree{}
}

func TestCiblesVisibles(t *testing.T) {
	p := stand(t, OptionsStand{})
	for _, c := range p.Cibles {
		// La ligne de visée passe au-dessus du sol sur tout le trajet.
		for k := 1; k < 100; k++ {
			q := p.Oeil.Add(c.Plaque.Centre.Sub(p.Oeil).Mul(float64(k) / 100))
			if q.Y < p.Relief.Hauteur(q.X, q.Z)+0.2 {
				t.Fatalf("%s cachée par le relief à %d %% du trajet", c.Nom, k)
			}
		}
	}
	if p.CibleVisee() != 0 {
		t.Fatalf("cible visée au départ : %d, la plaque de 50 m attendue", p.CibleVisee())
	}
}

func TestToucheAuZero(t *testing.T) {
	p := stand(t, OptionsStand{SansVent: true, SansTremblement: true})
	// Zéro de la .22 LR à 50 m : repère 2 du tambour (pas de 25 m).
	if p.DistanceTambour() != 50 {
		t.Fatalf("tambour au départ sur %.0f m, 50 m attendu", p.DistanceTambour())
	}
	imp, e := tirerSur(t, p, 0)
	if imp.Cible != 0 || !e.Touche {
		t.Fatalf("plaque de 50 m manquée : %+v", e)
	}
	if !e.Ecart || abs(e.EcartDroite) > 0.01 || abs(e.EcartHaut) > 0.02 {
		t.Fatalf("impact loin du centre : %s", e.Resume())
	}
	if p.Cibles[0].Touches != 1 || p.Cibles[0].VitesseAngle == 0 {
		t.Fatal("la plaque touchée devrait compter l'impact et se balancer")
	}
}

func TestAltitudeTapeHaut(t *testing.T) {
	// Le tambour est gradué au niveau de la mer : à 2 200 m, l'air plus léger
	// fait passer la balle un peu au-dessus, mais elle touche la plaque.
	p := stand(t, OptionsStand{SansVent: true, SansTremblement: true})
	p.TournerHausse(16) // de 2 à 6 : 150 m
	if p.DistanceTambour() != 150 {
		t.Fatalf("tambour sur %.0f m", p.DistanceTambour())
	}
	_, e := tirerSur(t, p, 2)
	if !e.Touche || e.EcartHaut <= 0.01 || e.EcartHaut > 0.15 {
		t.Fatalf("à 150 m : %s", e.Resume())
	}
}

func TestMauvaiseHausse(t *testing.T) {
	// Tambour resté sur 50 m pour la plaque de 150 m : la balle passe dessous.
	p := stand(t, OptionsStand{SansVent: true, SansTremblement: true})
	imp, e := tirerSur(t, p, 2)
	if imp.Cible != -1 || e.Touche {
		t.Fatalf("la plaque de 150 m ne devrait pas être touchée : %s", e.Resume())
	}
	if e.Ecart && e.EcartHaut > -0.3 {
		t.Fatalf("la balle devrait passer bien sous la plaque : %s", e.Resume())
	}
}

func TestVentDeDroite(t *testing.T) {
	// Vent de l'est (de la droite, on tire vers le nord) : la balle part à gauche.
	p := stand(t, OptionsStand{SansTremblement: true})
	p.Vent = Vent{VitesseMS: 4, ProvenanceDeg: 90}
	p.TournerHausse(8) // 100 m
	_, e := tirerSur(t, p, 1)
	if !e.Ecart || e.EcartDroite > -0.05 {
		t.Fatalf("la balle devrait partir à gauche : %s", e.Resume())
	}
	if h := e.VentHeure; h < 2.5 || h > 3.5 {
		t.Fatalf("vent noté à %.1f h, 3 h attendu", h)
	}
	// Corriger la dérive vers la droite ramène la balle.
	p.TournerDerive(int(math.Round(-e.EcartDroite / e.Distance * 1000 / p.Derive.ClicMrad)))
	_, e2 := tirerSur(t, p, 1)
	if abs(e2.EcartDroite) > abs(e.EcartDroite)/3 {
		t.Fatalf("après correction : %s (avant : %s)", e2.Resume(), e.Resume())
	}
}

func TestSouffle(t *testing.T) {
	p := stand(t, OptionsStand{})
	d0, h0 := ampleur(p)
	p.RetenirSouffle(true)
	d1, h1 := ampleur(p)
	if d1+h1 >= (d0+h0)/2 {
		t.Fatalf("retenir son souffle devrait calmer la visée : %.3f → %.3f", d0+h0, d1+h1)
	}
	for range 600 {
		p.Avancer(1.0/60, 1)
	}
	if p.Souffle() != 0 {
		t.Fatalf("souffle de %.2f après 10 s", p.Souffle())
	}
}

// ampleur mesure le tremblement maximal sur deux secondes.
func ampleur(p *Partie) (d, h float64) {
	for range 120 {
		p.Avancer(1.0/60, 1)
		x, y := p.Tremblement()
		d, h = max(d, abs(x)), max(h, abs(y))
	}
	return d, h
}

func TestTournerReglages(t *testing.T) {
	p := stand(t, OptionsStand{})
	p.TournerHausse(-100)
	if p.PositionTambour != 0 {
		t.Fatalf("tambour sous 0 : %v", p.PositionTambour)
	}
	p.TournerHausse(1000)
	if p.PositionTambour != 6 {
		t.Fatalf("tambour au-delà du dernier repère : %v", p.PositionTambour)
	}
	p.TournerDerive(1000)
	if p.DeriveMrad() < 10 || p.DeriveMrad() > 11 {
		t.Fatalf("dérive maximale : %.2f mrad", p.DeriveMrad())
	}
}

func TestEquiperLunetteTactique(t *testing.T) {
	p := stand(t, OptionsStand{Calibre: "308win", Lunette: "tactique-525"})
	if p.Tambour != nil {
		t.Fatal("la lunette tactique n'a pas de tambour")
	}
	p.TournerHausse(25)
	if e := p.ElevationMrad(); e < 2.49 || e > 2.51 {
		t.Fatalf("25 clics de 0,1 mrad : %.3f mrad", e)
	}
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
