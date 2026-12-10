package jeu

import (
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// OptionsStand règle le stand ; la valeur zéro donne le stand normal.
type OptionsStand struct {
	SansVent                   bool // air calme (pour les tests et l'apprentissage)
	SansTremblement            bool
	Calibre, Munition, Lunette string // vides : l'arme par défaut du stand
	// Conditions : météo et altitude ; nil pour celles du stand.
	Conditions *Conditions
}

// plan d'un stand : relief, table, cibles et drapeaux.
type plan struct {
	lieu       string
	vallee     monde.Vallee
	table      float64 // abscisse (X) de la table de tir, sur l'axe de la vallée
	cibles     []planCible
	drapeaux   []float64 // distances des drapeaux
	decalDrap  float64   // décalage latéral des drapeaux
	conditions Conditions
	defaut     [3]string // calibre, munition, lunette par défaut
	premiere   int       // cible visée au départ
}

type planCible struct{ dist, decal, rayon float64 }

func construire(pl plan, cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	relief := pl.vallee.Generer()
	// La table de tir, au sud, sur une plate-forme aplanie.
	tx, tz := pl.table, 0.0
	relief.Aplanir(tx, tz, 6)

	cond := pl.conditions
	if o.Conditions != nil {
		cond = *o.Conditions
	}
	p := &Partie{
		Lieu:        pl.lieu,
		Conditions:  cond,
		Atmo:        cond.Atmosphere(),
		Relief:      relief,
		Vent:        cond.vent(0), // la ligne de tir des stands suit le nord
		Oscillation: 0.5,
		souffle:     1,
	}
	if o.SansVent {
		p.Vent = Vent{}
	}
	if o.SansTremblement {
		p.Oscillation = 0
	}
	// Assis à la table : l'œil à 1,25 m au-dessus du sol.
	p.Oeil = balistique.Vec3{X: tx, Y: relief.Hauteur(tx, tz) + 1.25, Z: tz}

	for _, c := range pl.cibles {
		// La plaque est à c.dist de la table, en ligne droite.
		x, z := tx+math.Sqrt(c.dist*c.dist-c.decal*c.decal), tz+c.decal
		sol := relief.Hauteur(x, z)
		centre := balistique.Vec3{X: x, Y: sol + 1.0, Z: z}
		p.Cibles = append(p.Cibles, Cible{
			Nom:      fmt.Sprintf("Plaque de %.0f m", c.dist),
			Plaque:   monde.PlaqueFaceA(centre, p.Oeil, c.rayon),
			Pied:     balistique.Vec3{X: x, Y: sol, Z: z},
			Distance: centre.Sub(p.Oeil).Norme(),
		})
	}
	for _, d := range pl.drapeaux {
		x, z := tx+d, tz+pl.decalDrap
		p.Drapeaux = append(p.Drapeaux, Drapeau{Pied: balistique.Vec3{X: x, Y: relief.Hauteur(x, z), Z: z}, Hauteur: 3})
	}

	cal, mun, l := o.Calibre, o.Munition, o.Lunette
	if cal == "" {
		cal, mun = pl.defaut[0], pl.defaut[1]
	}
	if l == "" {
		l = pl.defaut[2]
	}
	if err := p.Equiper(cat, lun, cal, mun, l); err != nil {
		return nil, err
	}
	pt := balistique.PointageVers(p.Oeil, p.Cibles[pl.premiere].Plaque.Centre)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	return p, nil
}

// NouveauStand prépare le stand de Grigori (chapitre 1) : une vallée à
// 2 200 m, une table de tir au sud et trois plaques vers le nord, à 50, 100
// et 150 m, avec des drapeaux pour lire le vent.
func NouveauStand(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	return construire(plan{
		lieu: "Le stand du vieil homme",
		vallee: monde.Vallee{
			Graine: 1986, Points: 129, Pas: 4,
			PenteFond: 0.04, HauteurParoi: 140, DemiCouloir: 35,
		},
		table:      -200,
		cibles:     []planCible{{50, -3, 0.10}, {100, 4, 0.15}, {150, -2, 0.20}},
		drapeaux:   []float64{25, 75, 125},
		decalDrap:  9,
		conditions: Conditions{AltitudeM: 2200, TempC: 18, HumiditePct: 25, VentMS: 3, VentHeure: 2.5, Rafales: RafalesMoyennes},
		defaut:     [3]string{"22lr", "std", "toz-grigori"},
	}, cat, lun, o)
}

// NouvelExercice prépare le stand d'exercice : une grande vallée à 2 200 m et
// dix plaques de 100 à 1 000 m, de plus en plus grandes, décalées tour à
// tour à gauche et à droite pour ne pas se cacher. L'arme et la lunette se
// choisissent librement.
func NouvelExercice(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	var cibles []planCible
	for k := 1; k <= 10; k++ {
		d := float64(k) * 100
		// L'écart à l'axe grandit avec la distance (17 mrad à 100 m, 62 mrad
		// à 1 000 m) : chaque plaque a son propre gisement et aucune ne se
		// cache derrière une plus proche.
		decal := (12 + 5*float64(k)) / 1000 * d
		if k%2 == 1 {
			decal = -decal
		}
		cibles = append(cibles, planCible{d, decal, 0.1 + 0.0004*d})
	}
	var drapeaux []float64
	for d := 50.0; d <= 1000; d += 100 {
		drapeaux = append(drapeaux, d)
	}
	return construire(plan{
		lieu: "Stand d'exercice",
		vallee: monde.Vallee{
			Graine: 2026, Points: 176, Pas: 8,
			PenteFond: 0.04, HauteurParoi: 320, DemiCouloir: 90,
		},
		table:      -600,
		cibles:     cibles,
		drapeaux:   drapeaux,
		decalDrap:  32,
		conditions: ConditionsStand,
		defaut:     [3]string{"762x54r", "7n1", "pso1"},
	}, cat, lun, o)
}
