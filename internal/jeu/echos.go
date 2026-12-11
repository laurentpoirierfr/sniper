package jeu

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/acoustique"
)

// TirSonore : ce qui fait le son du coup, pour la munition en service.
func (p *Partie) TirSonore() acoustique.Tir {
	return acoustique.Tir{
		MasseG: p.Munition.MasseG, VitesseMS: p.Munition.VitesseMS,
		Silencieux: p.Munition.Silencieux, VitesseSon: p.Atmo.VitesseSon(),
	}
}

// Echos cherche ce qui renvoie le son autour du tireur : dans 36
// directions jusqu'à 1 500 m, la première paroi de la vallée qui dépasse l'oreille, ou le premier
// immeuble. Plus un écho vient de loin, plus il est faible et sourd. En
// forêt, les troncs ajoutent une réverbération diffuse.
func (p *Partie) Echos() acoustique.Lieu {
	c := p.Atmo.VitesseSon()
	o := p.Oeil
	var reflets []acoustique.Reflet

	const directions, pas, loin = 36, 5.0, 1500.0
	for k := range directions {
		a := 2 * math.Pi * float64(k) / directions
		dx, dz := math.Cos(a), math.Sin(a)
		for d := pas; d <= loin; d += pas {
			x, z := o.X+dx*d, o.Z+dz*d
			paroi := p.Relief.Hauteur(x, z) > o.Y+2
			immeuble := false
			for _, b := range p.Blocs {
				if x > b.Min.X && x < b.Max.X && z > b.Min.Z && z < b.Max.Z && b.Max.Y > o.Y-0.3*d {
					if !(o.X > b.Min.X && o.X < b.Max.X && o.Z > b.Min.Z && o.Z < b.Max.Z) {
						immeuble = true
						break
					}
				}
			}
			if !paroi && !immeuble {
				continue
			}
			// Chaque direction ne porte qu'une part du son : une paroi qui
			// fait face renvoie l'écho de plusieurs directions à la fois.
			g := 0.05
			if immeuble {
				g = 0.07 // le béton renvoie mieux que la pente d'éboulis
			}
			reflets = append(reflets, acoustique.Reflet{
				Retard: 2 * d / c, Gain: g * math.Min(1, 60/d), Sourd: math.Min(1, 2*d/1200),
			})
			break
		}
	}
	l := acoustique.Lieu{Reflets: acoustique.Garder(reflets, 8)}
	if p.Paysage == Foret {
		l.Diffus = 0.35
	}
	return l
}
