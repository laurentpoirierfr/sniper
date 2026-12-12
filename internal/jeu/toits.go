package jeu

import (
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/internal/monde"
)

// poserSurLesToits ajoute, au stand de la tour, une plaque au milieu du
// toit d'un immeuble pour chacune des distances voulues : celui dont le
// toit est le plus près de cette distance, à 50 m près, d'où la plaque se
// voit en entier depuis le poste. Le milieu des toits est libre : la cage
// d'escalier, les réservoirs et la parabole sont dans les coins
// (blender/immeubles.py). Le tir descend, plus ou moins selon la hauteur de
// l'immeuble, et les autres immeubles arrêtent la balle. Les toits
// alternent : un haut (cinq étages et plus), un bas, et ainsi de suite.
func (p *Partie) poserSurLesToits(distances []float64) {
	pris := map[int]bool{p.Tour: true}
	for k, voulue := range distances {
		meilleur, ecart := -1, 60.0
		var centre, pied vec
		for i, b := range p.Blocs {
			etages := TypesImmeubles[b.Type].Etages
			if pris[i] || etages < 2 || (etages >= 5) != (k%2 == 0) {
				continue
			}
			r := 0.1 + 0.0004*voulue
			pd := vec{X: (b.Min.X + b.Max.X) / 2, Y: b.Max.Y, Z: (b.Min.Z + b.Max.Z) / 2}
			c := pd.Add(vec{Y: 1})
			e := math.Abs(c.Sub(p.Oeil).Norme() - voulue)
			if e >= ecart || !p.voitPlaque(c, r) {
				continue
			}
			meilleur, ecart, centre, pied = i, e, c, pd
		}
		if meilleur < 0 {
			continue
		}
		pris[meilleur] = true
		d := centre.Sub(p.Oeil).Norme()
		p.Cibles = append(p.Cibles, Cible{
			Nom:      fmt.Sprintf("Toit à %.0f m (%s)", d, TypesImmeubles[p.Blocs[meilleur].Type].Nom),
			Plaque:   monde.PlaqueFaceA(centre, p.Oeil, 0.1+0.0004*d),
			Pied:     pied,
			Distance: d,
			Objet:    -1,
		})
	}
}

// voitPlaque dit si, depuis l'œil, rien ne cache le centre ni le bord
// d'une plaque de rayon r : ni le relief, ni un immeuble.
func (p *Partie) voitPlaque(c vec, r float64) bool {
	for _, q := range []vec{c, c.Add(vec{Y: r}), c.Add(vec{Y: -r}), c.Add(vec{Z: r}), c.Add(vec{Z: -r})} {
		for _, b := range p.Blocs {
			if _, ok := b.Traverse(p.Oeil, q); ok {
				return false
			}
		}
		for k := 1; k < 100; k++ {
			s := p.Oeil.Add(q.Sub(p.Oeil).Mul(float64(k) / 100))
			if s.Y < p.Relief.Hauteur(s.X, s.Z)+0.3 {
				return false
			}
		}
	}
	return true
}
