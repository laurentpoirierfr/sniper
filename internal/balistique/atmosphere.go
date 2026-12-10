// Package balistique simule la trajectoire d'une balle :
// gravité, traînée aérodynamique (modèle G1), densité de l'air
// (altitude, température, humidité), vent par zones et tir incliné.
//
// Repère : X = vers la cible (horizontal), Y = vers le haut, Z = vers la droite du tireur.
// Unités SI partout (m, s, kg) sauf mention contraire.
package balistique

import "math"

const (
	gravite     = 9.80665
	rAirSec     = 287.058 // J/(kg·K)
	rVapeur     = 461.495 // J/(kg·K)
	pressionMer = 101325.0
	gammaAir    = 1.4
	kelvin      = 273.15
)

// Atmosphere décrit les conditions de tir.
type Atmosphere struct {
	AltitudeM   float64 // altitude du tireur
	TempC       float64 // température en °C
	HumiditePct float64 // humidité relative 0..100
	PressionHPa float64 // pression au poste de tir ; 0 = déduite de l'altitude
}

// Standard renvoie l'atmosphère de référence (niveau de la mer, 15 °C, air sec).
func Standard() Atmosphere {
	return Atmosphere{AltitudeM: 0, TempC: 15, HumiditePct: 0}
}

// Pression renvoie la pression au poste de tir en pascals.
func (a Atmosphere) Pression() float64 {
	if a.PressionHPa > 0 {
		return a.PressionHPa * 100
	}
	return pressionMer * math.Pow(1-2.25577e-5*a.AltitudeM, 5.25588)
}

// pressionVapeurSat : formule de Tetens, en pascals.
func pressionVapeurSat(tc float64) float64 {
	return 610.78 * math.Pow(10, 7.5*tc/(tc+237.3))
}

// Densite renvoie la masse volumique de l'air humide en kg/m³.
// L'air humide est légèrement moins dense que l'air sec.
func (a Atmosphere) Densite() float64 {
	t := a.TempC + kelvin
	p := a.Pression()
	pv := clamp(a.HumiditePct, 0, 100) / 100 * pressionVapeurSat(a.TempC)
	pd := p - pv
	return pd/(rAirSec*t) + pv/(rVapeur*t)
}

// VitesseSon renvoie la vitesse du son en m/s.
func (a Atmosphere) VitesseSon() float64 {
	return math.Sqrt(gammaAir * rAirSec * (a.TempC + kelvin))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
