package jeu

import (
	"math"
	"math/rand/v2"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Espece : ce qui pousse ou traîne au sol, pour le décor seulement : la
// balle traverse une touffe ou un buisson sans être déviée.
type Espece int

const (
	Touffe    Espece = iota // touffe d'herbe, 0,5 m
	Buisson                 // buisson de la steppe, 1 m de large
	Genevrier               // genévrier, 2 m de haut
	Cailloux                // plaque de cailloux, 2 m
)

// Plante : une plante ou une plaque de cailloux, à son pied, à Taille fois
// la taille de son modèle.
type Plante struct {
	Espece Espece
	Pied   balistique.Vec3
	Taille float64
}

// Hauteur renvoie la hauteur de la plante, en m.
func (pl Plante) Hauteur() float64 {
	return pl.Taille * [...]float64{Touffe: 0.5, Buisson: 0.8, Genevrier: 2, Cailloux: 0.1}[pl.Espece]
}

// semis : combien de tirages pour chaque espèce, et jusqu'où devant le
// tireur (les petites choses ne se voient pas de loin).
type semis struct {
	espece           Espece
	essais           int
	portee           float64
	tailleMin, ecart float64
}

// semerPlantes couvre la vallée d'herbes, de buissons, de genévriers et
// de cailloux selon le paysage. Rien de ce qui dépasse le sol ne masque une
// plaque : les buissons et les genévriers restent loin des lignes de visée.
func (p *Partie) semerPlantes(graine uint64, portee, largeur float64) {
	var s []semis
	switch p.Paysage {
	case Foret:
		s = []semis{{Touffe, 3000, 350, 0.7, 0.7}, {Buisson, 500, portee + 150, 0.7, 0.8}, {Genevrier, 150, portee + 150, 0.6, 0.6}, {Cailloux, 500, 300, 0.6, 0.8}}
	case Ville:
		s = []semis{{Touffe, 1600, 350, 0.6, 0.6}, {Buisson, 300, portee + 150, 0.6, 0.7}, {Cailloux, 800, 350, 0.6, 0.8}}
	default:
		s = []semis{{Touffe, 2400, 400, 0.6, 0.8}, {Buisson, 900, portee + 200, 0.6, 0.9}, {Genevrier, 200, portee + 200, 0.6, 0.8}, {Cailloux, 900, 350, 0.6, 0.9}}
	}
	alea := rand.New(rand.NewPCG(graine, 17))
	for _, e := range s {
		for range e.essais {
			x := p.Oeil.X - 30 + alea.Float64()*(e.portee+30)
			z := (alea.Float64()*2 - 1) * largeur
			pl := Plante{Espece: e.espece, Taille: e.tailleMin + e.ecart*alea.Float64()}
			if !p.placeLibre(x, z, pl) {
				continue
			}
			pl.Pied = balistique.Vec3{X: x, Y: p.Relief.Hauteur(x, z), Z: z}
			p.Plantes = append(p.Plantes, pl)
		}
	}
}

// placeLibre : la plante tient là sans gêner le tir ni pousser dans un
// rocher, un tronc ou un immeuble.
func (p *Partie) placeLibre(x, z float64, pl Plante) bool {
	rayon := pl.Taille * [...]float64{Touffe: 0.3, Buisson: 0.6, Genevrier: 0.8, Cailloux: 1}[pl.Espece]
	marge := 1.2 // les touffes et les cailloux restent sous la ligne de visée
	if pl.Espece == Buisson || pl.Espece == Genevrier {
		marge = rayon + pl.Hauteur() + 2
	}
	if p.degage(x, z) < marge || math.Hypot(x-p.Oeil.X, z-p.Oeil.Z) < 4 {
		return false
	}
	for _, r := range p.Rochers {
		if math.Hypot(r.Centre.X-x, r.Centre.Z-z) < r.Rayon+rayon {
			return false
		}
	}
	for _, a := range p.Arbres {
		if math.Hypot(a.Pied.X-x, a.Pied.Z-z) < a.Rayon+rayon+0.3 {
			return false
		}
	}
	for _, b := range p.Blocs {
		if x > b.Min.X-rayon-1 && x < b.Max.X+rayon+1 && z > b.Min.Z-rayon-1 && z < b.Max.Z+rayon+1 {
			return false
		}
	}
	return true
}
