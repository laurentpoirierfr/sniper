package jeu

import (
	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// OptionsStand règle le stand ; la valeur zéro donne le stand normal.
type OptionsStand struct {
	SansVent                   bool // air calme (pour les tests et l'apprentissage)
	SansTremblement            bool
	Calibre, Munition, Lunette string // vides : la TOZ-8 de Grigori
}

// NouveauStand prépare le stand de Grigori (chapitre 1) : une vallée à
// 2 200 m, une table de tir au sud et trois plaques vers le nord, à 50, 100
// et 150 m, avec des drapeaux pour lire le vent.
func NouveauStand(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	relief := monde.Vallee{
		Graine: 1986, Points: 129, Pas: 4,
		PenteFond: 0.04, HauteurParoi: 140, DemiCouloir: 35,
	}.Generer()

	// La table de tir, au sud, sur une plate-forme aplanie.
	tx, tz := -200.0, 0.0
	relief.Aplanir(tx, tz, 6)

	p := &Partie{
		Lieu:        "Le stand du vieil homme",
		Atmo:        balistique.Atmosphere{AltitudeM: 2200, TempC: 18, HumiditePct: 25},
		Relief:      relief,
		Vent:        Vent{VitesseMS: 3, ProvenanceDeg: 75, Rafales: 0.35, Tournant: 25},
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

	for _, c := range []struct {
		nom         string
		dist, decal float64
		rayon       float64
	}{
		{"Plaque de 50 m", 50, -3, 0.10},
		{"Plaque de 100 m", 100, 4, 0.15},
		{"Plaque de 150 m", 150, -2, 0.20},
	} {
		x, z := tx+c.dist, tz+c.decal
		sol := relief.Hauteur(x, z)
		centre := balistique.Vec3{X: x, Y: sol + 1.0, Z: z}
		p.Cibles = append(p.Cibles, Cible{
			Nom:      c.nom,
			Plaque:   monde.PlaqueFaceA(centre, p.Oeil, c.rayon),
			Pied:     balistique.Vec3{X: x, Y: sol, Z: z},
			Distance: centre.Sub(p.Oeil).Norme(),
		})
	}
	for _, d := range []float64{25, 75, 125} {
		x, z := tx+d, tz+9
		p.Drapeaux = append(p.Drapeaux, Drapeau{Pied: balistique.Vec3{X: x, Y: relief.Hauteur(x, z), Z: z}, Hauteur: 3})
	}

	cal, mun, l := o.Calibre, o.Munition, o.Lunette
	if cal == "" {
		cal, mun, l = "22lr", "std", "toz-grigori"
	}
	if err := p.Equiper(cat, lun, cal, mun, l); err != nil {
		return nil, err
	}
	// Le tireur regarde la plaque de 50 m.
	pt := balistique.PointageVers(p.Oeil, p.Cibles[0].Plaque.Centre)
	p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	return p, nil
}
