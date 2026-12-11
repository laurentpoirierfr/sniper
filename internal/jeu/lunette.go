package jeu

import "math"

// Distances de la molette de parallaxe ; la dernière vaut l'infini.
var crans = []float64{10, 15, 20, 30, 40, 50, 75, 100, 150, 200, 300, 400, 500, 600, 800, 1000, math.Inf(1)}

// TournerParallaxe fait tourner la molette de mise au point de n crans,
// sur une lunette qui en a une. Elle renvoie vrai si la mise au point a changé.
func (p *Partie) TournerParallaxe(n int) bool {
	pa := p.Lunette.Parallaxe
	if !pa.Reglable {
		return false
	}
	i := 0
	for i < len(crans)-1 && crans[i] < p.MiseAuPoint-1e-9 {
		i++
	}
	j := max(0, min(len(crans)-1, i+n))
	for j < len(crans)-1 && crans[j] < pa.MinM {
		j++
	}
	avant := p.MiseAuPoint
	p.MiseAuPoint = crans[j]
	return p.MiseAuPoint != avant
}

// RegleEclairage change l'intensité du réticule éclairé de n crans.
func (p *Partie) RegleEclairage(n int) {
	if p.Lunette.Eclairage {
		p.Eclairage = max(0, min(5, p.Eclairage+n))
	}
}

// Excentrage renvoie la position de l'œil derrière l'oculaire (0 = centré,
// ±1 = au bord de la pupille de sortie) : la tête bouge lentement avec la
// respiration, beaucoup moins quand le tireur retient son souffle.
func (p *Partie) Excentrage() (droite, haut float64) {
	t := p.Temps
	a := 0.55
	if p.retient {
		a = 0.15
	}
	if p.Oscillation == 0 {
		a = 0
	}
	return a * (0.7*math.Sin(0.31*t+0.4) + 0.3*math.Sin(0.83*t+2.1)),
		a * (0.7*math.Sin(0.27*t+1.3) + 0.3*math.Sin(0.71*t+0.2))
}

// ErreurParallaxe renvoie le glissement apparent de la cible visée (ou du
// sol à 300 m) par rapport au réticule, en mrad, dû à l'œil décentré et à
// une mise au point sur une autre distance.
func (p *Partie) ErreurParallaxe() (droite, haut float64) {
	d := 300.0
	if i := p.CibleVisee(); i >= 0 {
		d = p.Cibles[i].Distance
	}
	ex, ey := p.Excentrage()
	return p.Lunette.ErreurParallaxeMrad(p.MiseAuPoint, d, ex), p.Lunette.ErreurParallaxeMrad(p.MiseAuPoint, d, ey)
}
