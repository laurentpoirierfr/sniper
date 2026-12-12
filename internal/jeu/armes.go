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
	// ChauffeC : ce que chaque coup ajoute, en °C, à la température du
	// canon.
	ChauffeC float64
	// DecalageMrad : de combien, en mrad par degré du canon au-dessus de
	// l'air, le point d'impact se déplace quand le canon chauffe (il se
	// dilate et se cintre), et vers où : Droite et Haut, un vecteur unité.
	DecalageMrad, Droite, Haut float64
	// FroidMrad : de combien, en mrad, le premier coup à canon froid
	// s'écarte des suivants, et vers où (FroidDroite, FroidHaut, un vecteur
	// unité) ; PropreMrad : de combien s'écarte, en plus, et vers le bas,
	// le premier coup dans un canon qu'on vient de nettoyer.
	FroidMrad, FroidDroite, FroidHaut float64
	PropreMrad                        float64
	// Encrasse : le nombre de coups au-delà duquel le canon, encrassé,
	// disperse de plus en plus.
	Encrasse int
}

// Fusils : le fusil de chaque lunette (le même que le rendu dessine). Un
// canon lourd de précision bouge peu en chauffant ; un canon fin, plus.
var Fusils = map[string]Fusil{
	"pu":           {"Mosin-Nagant 91/30", 1.5, 4, 0.010, 0.45, 0.89, 0.35, 0.6, 0.8, 0.3, 40},
	"pso1":         {"SVD Dragounov", 1.1, 4, 0.008, 0.45, 0.89, 0.30, -0.6, 0.8, 0.25, 60},
	"pso1-1":       {"VSS Vintorez", 2.5, 3, 0.010, -0.3, 0.95, 0.30, 0.8, -0.6, 0.3, 30},
	"toz-grigori":  {"TOZ-8M", 1.0, 0.5, 0.004, 0, 1, 0.10, 0, 1, 0.1, 50},
	"tactique-525": {"fusil de précision à verrou", 0.5, 4, 0.003, 0.3, 0.95, 0.10, 0.6, -0.8, 0.15, 80},
	"m3a":          {"Remington M24", 0.8, 4, 0.005, 0.3, 0.95, 0.15, 0, -1, 0.2, 80},
}

// CoupsDepuisNettoyage au départ : le tireur a nettoyé son arme, puis tiré
// deux balles d'encrassement, comme on le fait avant d'aller tirer pour de
// bon ; le premier coup n'est plus que celui d'un canon froid.
const coupsAuDepart = 2

// Froid dit si le canon est froid : à moins de 2 °C de l'air.
func (p *Partie) Froid() bool { return p.Excedent() < 2 }

// Encrassement renvoie de combien, de 0 à 1, le canon est encrassé : 0
// jusqu'au seuil du fusil, 1 au double.
func (p *Partie) Encrassement() float64 {
	s := float64(p.Fusil.Encrasse)
	if s <= 0 {
		return 0
	}
	return math.Max(0, math.Min(1, (float64(p.CoupsDepuisNettoyage)-s)/s))
}

// Nettoyer passe l'écouvillon : le canon est propre, et son premier coup
// s'écartera.
func (p *Partie) Nettoyer() {
	if p.Balle == nil {
		p.CoupsDepuisNettoyage = 0
	}
}

// refroidissement : la constante de temps, en s, du canon qui revient à
// la température de l'air.
const refroidissement = 360.0

// Excedent renvoie de combien, en °C, le canon est plus chaud que l'air.
func (p *Partie) Excedent() float64 { return math.Max(0, p.Canon-p.Conditions.TempC) }

// TemperaturePoudre : la poudre est à la température de l'air, plus un
// quart de la chaleur du canon, où la cartouche attend son tour.
func (p *Partie) TemperaturePoudre() float64 { return p.Conditions.TempC + 0.25*p.Excedent() }

// MirageCanon renvoie, de 0 à 1, la force du mirage que fait au-dessus du
// canon l'air qu'il chauffe : rien sous 10 °C de plus que l'air, tout à 50.
func (p *Partie) MirageCanon() float64 {
	if !p.Chauffe {
		return 0
	}
	return math.Max(0, math.Min(1, (p.Excedent()-10)/40))
}

// refroidir : le canon revient vers la température de l'air.
func (p *Partie) refroidir(dt float64) {
	p.Canon = p.Conditions.TempC + (p.Canon-p.Conditions.TempC)*math.Exp(-dt/refroidissement)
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
	if p.DispersionMrad <= 0 && p.EcartVitesseMS <= 0 && !p.Chauffe || p.alea == nil {
		return vel
	}
	v := vel.Norme()
	nv := v + p.alea.NormFloat64()*p.EcartVitesseMS
	u := vel.Mul(1 / v)
	droite := u.Vectoriel(vec{Y: 1})
	droite = droite.Mul(1 / droite.Norme())
	haut := droite.Vectoriel(u)
	// Le canon chaud : le groupe s'élargit, et se déplace ; le canon froid,
	// ou propre, écarte le premier coup ; encrassé, il disperse plus.
	sigma, dh, dv := p.DispersionMrad/1000, 0.0, 0.0
	if p.Chauffe {
		f := p.Fusil
		x := p.Excedent()
		sigma *= (1 + x/100) * (1 + 0.6*p.Encrassement())
		dh, dv = f.DecalageMrad*x*f.Droite/1000, f.DecalageMrad*x*f.Haut/1000
		if p.Froid() {
			dh += f.FroidMrad * f.FroidDroite / 1000
			dv += f.FroidMrad * f.FroidHaut / 1000
		}
		if p.CoupsDepuisNettoyage == 0 {
			dv -= f.PropreMrad / 1000
		}
	}
	dh += p.alea.NormFloat64() * sigma
	dv += p.alea.NormFloat64() * sigma
	w := u.Add(droite.Mul(dh)).Add(haut.Mul(dv))
	return w.Mul(nv / w.Norme())
}
