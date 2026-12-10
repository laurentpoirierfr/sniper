package balistique

import (
	"fmt"
	"math"
)

// Tourelle : bouton de réglage d'une lunette, avec la valeur d'un clic.
type Tourelle struct {
	Nom      string
	ClicMrad float64
}

// Millième russe (« тысячная ») : 1/6000 de tour, soit ≈ 1,047 mrad.
const MilliemeRusse = 2 * math.Pi / 6000 * 1000

var (
	TourelleMrad    = Tourelle{"0,1 mrad", 0.1}
	TourelleMOA     = Tourelle{"1/4 MOA", 0.25 * math.Pi / 180 / 60 * 1000}
	TourellePSO1Lat = Tourelle{"PSO-1 dérive 0,5 millième", 0.5 * MilliemeRusse}
)

// Clics renvoie le nombre de clics (arrondi) pour une correction en mrad.
func (t Tourelle) Clics(mrad float64) int { return int(math.Round(mrad / t.ClicMrad)) }

// Mrad renvoie la correction correspondant à un nombre de clics.
func (t Tourelle) Mrad(clics int) float64 { return float64(clics) * t.ClicMrad }

// TambourBDC modélise un tambour de hausse gradué en distances (comme la PSO-1 :
// repères 1 à 10 = 100 à 1 000 m). Les repères sont calculés pour une munition
// et des conditions de référence ; avec une autre munition ou en altitude,
// le repère ne tombe plus juste : au tireur de compenser.
type TambourBDC struct {
	Nom  string
	Pas  float64   // mètres par repère (100 pour la PSO-1)
	Elev []float64 // élévation en mrad pour chaque repère (index 0 = repère 0)
}

// NouveauTambourBDC calcule les repères pour un projectile de référence.
func NouveauTambourBDC(nom string, p Projectile, a Arme, reperes int, pas float64) (*TambourBDC, error) {
	pts, err := Simuler(Tir{Proj: p, Arme: a, Atmo: a.AtmoZero}, pas, pas*float64(reperes))
	if err != nil {
		return nil, err
	}
	if len(pts) < reperes {
		return nil, fmt.Errorf("munition de référence trop courte pour %d repères", reperes)
	}
	t := &TambourBDC{Nom: nom, Pas: pas, Elev: make([]float64, reperes+1)}
	for i, pt := range pts[:reperes] {
		t.Elev[i+1] = -pt.ChuteMrad
	}
	return t, nil
}

// Elevation renvoie l'élévation (mrad) pour une position du tambour, interpolée.
// Position 3.5 = entre les repères 3 et 4.
func (t *TambourBDC) Elevation(position float64) float64 {
	position = clamp(position, 0, float64(len(t.Elev)-1))
	i := int(position)
	if i >= len(t.Elev)-1 {
		return t.Elev[len(t.Elev)-1]
	}
	f := position - float64(i)
	return t.Elev[i] + (t.Elev[i+1]-t.Elev[i])*f
}
