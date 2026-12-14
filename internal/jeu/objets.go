package jeu

import (
	"math"

	"github.com/laurentpoirierfr/sniper/internal/monde"
)

// Objet : une chose posée au sol, que la balle peut toucher : un véhicule,
// une radio, un fût, un homme. Le rendu le dessine avec le modèle
// Modele-Variante de blender/col.py.
type Objet struct {
	Nom      string
	Modele   string
	Variante int
	Pied     vec
	Cap      float64 // vers où regarde l'avant, en radians depuis +X vers +Z
	Boite    monde.Boite
	Touches  int
}

// Gabarit : longueur, largeur et hauteur d'un modèle, en m.
type Gabarit struct{ Long, Large, Haut float64 }

// Gabarits : ceux des modèles de blender/col.py et des modèles importés
// (blender/importer.py).
var Gabarits = map[string]Gabarit{
	"pickup":       {3.56, 2.14, 1.88}, // le Humvee M998 importé
	"radio":        {0.6, 0.42, 0.68},
	"generateur":   {0.7, 0.52, 0.6},
	"fut":          {0.6, 0.6, 0.88},
	"camion":       {7.2, 2.5, 3.3},
	"homme":        {0.72, 0.95, 1.78}, // le soldat importé, bras écartés
	"abri":         {2.9, 2.45, 1.95},
	"tente":        {3.3, 2.5, 1.8},
	"panneau":      {0.95, 1.75, 1.35},
	"parabole":     {0.9, 1.1, 2.1},
	"relais":       {1.1, 0.7, 6.4},
	"projecteur":   {0.7, 0.7, 4.2},
	"mitrailleuse": {2.4, 1.3, 1.1},
	"couche":       {1.9, 0.6, 0.4}, // un homme couché derrière son fusil
	"arme":         {1.3, 0.3, 0.5}, // un fusil posé sur des sacs
	"sacs":         {0.5, 0.8, 0.3}, // deux sacs de sable
}

// poser pose un objet au sol en (x, z), l'avant vers cap ; renvoie son indice.
func (p *Partie) poser(nom, modele string, variante int, x, z, cap float64) int {
	g := Gabarits[modele]
	pied := vec{X: x, Y: p.Relief.Hauteur(x, z), Z: z}
	o := Objet{
		Nom: nom, Modele: modele, Variante: variante, Pied: pied, Cap: cap,
		Boite: monde.Boite{Centre: pied.Add(vec{Y: g.Haut / 2}), Demi: vec{X: g.Long / 2, Y: g.Haut / 2, Z: g.Large / 2}, Cap: cap},
	}
	p.Objets = append(p.Objets, o)
	return len(p.Objets) - 1
}

// point renvoie la position dans le monde d'un point de l'objet donné dans
// le repère de son modèle (Blender) : x vers l'avant, y vers sa gauche, z en haut.
func (o Objet) point(x, y, z float64) vec {
	c, s := math.Cos(o.Cap), math.Sin(o.Cap)
	return o.Pied.Add(vec{X: x*c + y*s, Y: z, Z: x*s - y*c})
}

// viserObjet fait d'une partie de l'objet i une cible : le moteur, la
// radio. La plaque, invisible, est le disque de rayon r posé là où la
// ligne de visée entre dans l'objet : la balle qui touche l'objet à cet
// endroit la rencontre avant la carrosserie.
func (p *Partie) viserObjet(i int, nom string, x, y, z, r float64) {
	o := p.Objets[i]
	zone := o.point(x, y, z)
	entree := zone
	if f, ok := o.Boite.Traverse(p.Oeil, zone); ok {
		entree = p.Oeil.Add(zone.Sub(p.Oeil).Mul(f))
	}
	u := p.Oeil.Sub(entree)
	u = u.Mul(1 / u.Norme())
	centre := entree.Add(u.Mul(0.03))
	p.Cibles = append(p.Cibles, Cible{
		Nom:      nom,
		Plaque:   monde.PlaqueFaceA(centre, p.Oeil, r),
		Pied:     o.Pied,
		Distance: centre.Sub(p.Oeil).Norme(),
		Objet:    i,
	})
}

// Lumiere : une lampe ou un feu, qui éclaire la nuit autour de lui.
type Lumiere struct {
	Pos vec
	// Couleur : la lumière qu'elle apporte tout près, par composante (1 :
	// autant que le plein jour).
	Couleur [3]float64
	// Portee : la distance, en m, où l'éclairement tombe de moitié.
	Portee float64
	// Objet : l'objet qui la porte, un projecteur ; touché à la lampe (sa
	// cible), il s'éteint ; touché au mât, non. −1 : elle ne s'éteint pas.
	Objet int
	Feu   bool // elle vacille
	// Dir et Ouverture : un projecteur éclaire dans un cône d'axe Dir
	// (unitaire) et de demi-angle Ouverture, en radians ; 0 : partout.
	Dir       vec
	Ouverture float64
}

// Allumee dit si la lumière éclaire encore.
func (p *Partie) Allumee(l Lumiere) bool {
	if l.Objet < 0 {
		return true
	}
	for _, c := range p.Cibles {
		if c.Objet == l.Objet && c.Touches > 0 {
			return false
		}
	}
	return true
}
