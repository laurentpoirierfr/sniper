package jeu

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Fusil : l'arme qui porte une lunette du catalogue, et sa précision.
type Fusil struct {
	Nom string
	// GroupeMOA : le diamètre, en minutes d'angle, d'un groupe de cinq
	// coups tirés au banc avec une bonne munition : ce que l'arme disperse
	// d'elle-même, tireur parfait.
	GroupeMOA float64
}

// Fusils : le fusil de chaque lunette (le même que le rendu dessine).
var Fusils = map[string]Fusil{
	"pu":           {"Mosin-Nagant 91/30", 1.5},
	"pso1":         {"SVD Dragounov", 1.1},
	"pso1-1":       {"VSS Vintorez", 2.5},
	"toz-grigori":  {"TOZ-8M", 1.0},
	"tactique-525": {"fusil de précision à verrou", 0.5},
	"m3a":          {"Remington M24", 0.8},
}

// moa : une minute d'angle, en mrad.
const moa = math.Pi / 180 / 60 * 1000

// DispersionMrad renvoie l'écart type, en mrad, de l'angle de départ de la
// balle sur chaque axe : en moyenne, cinq coups tirés ainsi font un groupe
// de 3,08 écarts types.
func (f Fusil) DispersionMrad() float64 { return f.GroupeMOA * moa / 3.08 }

// LatitudeVallee : la latitude de Darra-ye Sang, dans les montagnes du
// nord-est de l'Afghanistan, en degrés nord : celle de tous les stands.
const LatitudeVallee = 36.5

// effetsBalle : la dérive gyroscopique de la munition, dans l'air du stand,
// et la rotation de la Terre, dans le repère du monde.
func (p *Partie) effetsBalle() balistique.Effets {
	sg := p.Calibre.Stabilite(p.Munition, p.Atmo)
	return balistique.Effets{Gyro: balistique.CoeffGyro(sg), Terre: balistique.RotationTerre(p.Latitude)}
}

// disperser écarte la vitesse de départ d'un angle tiré au hasard, selon
// la dispersion de l'arme et de la munition, et change un peu sa norme,
// selon l'écart de vitesse de la munition.
func (p *Partie) disperser(vel vec) vec {
	if p.DispersionMrad <= 0 && p.EcartVitesseMS <= 0 || p.alea == nil {
		return vel
	}
	v := vel.Norme()
	nv := v + p.alea.NormFloat64()*p.EcartVitesseMS
	u := vel.Mul(1 / v)
	droite := u.Vectoriel(vec{Y: 1})
	droite = droite.Mul(1 / droite.Norme())
	haut := droite.Vectoriel(u)
	dh, dv := p.alea.NormFloat64()*p.DispersionMrad/1000, p.alea.NormFloat64()*p.DispersionMrad/1000
	w := u.Add(droite.Mul(dh)).Add(haut.Mul(dv))
	return w.Mul(nv / w.Norme())
}
