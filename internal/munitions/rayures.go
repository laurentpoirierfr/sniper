package munitions

import "github.com/laurentpoirierfr/sniper/internal/balistique"

// pasRayure : le pas de rayure, en m par tour, du canon des armes de
// chaque calibre (au pas à droite, comme toutes celles du jeu). Il fait
// tourner la balle, qui en tient sa stabilité et sa dérive gyroscopique.
var pasRayure = map[string]float64{
	"22lr":    0.406, // 1:16 pouces, la TOZ-8
	"9x39":    0.210, // la VSS
	"545x39":  0.200, // l'AK-74
	"762x39":  0.240, // l'AKM
	"762x54r": 0.240, // la SVD et le Mosin-Nagant
	"127x108": 0.381, // l'OSV-96, le KSVK
	"223rem":  0.178, // 1:7 pouces
	"243win":  0.203, // 1:8, pour les balles lourdes
	"65cm":    0.203, // 1:8
	"308win":  0.254, // 1:10, la .308 de Lina
	"3006":    0.254, // 1:10
	"300wm":   0.254, // 1:10
	"338lm":   0.254, // 1:10
	"50bmg":   0.381, // 1:15
}

// LongueurBalleM renvoie la longueur de la balle de la munition, en m :
// estimée d'après sa masse (balistique.LongueurBalle), sauf pour la .22 LR,
// une balle courte en plomb nu, à bout rond (11,4 mm).
func (c *Calibre) LongueurBalleM(m *Munition) float64 {
	if c.ID == "22lr" {
		return 0.0114
	}
	return balistique.LongueurBalle(m.Projectile(c))
}

// Stabilite renvoie le facteur de stabilité gyroscopique de la munition,
// tirée dans une arme du calibre, dans l'air donné.
func (c *Calibre) Stabilite(m *Munition, atmo balistique.Atmosphere) float64 {
	return balistique.Stabilite(m.Projectile(c), c.LongueurBalleM(m), c.PasRayureM(), atmo)
}

// PasRayureM renvoie le pas de rayure, en m par tour, des armes du calibre
// (0,254 m, 10 pouces, s'il est inconnu).
func (c *Calibre) PasRayureM() float64 {
	if p, ok := pasRayure[c.ID]; ok {
		return p
	}
	return 0.254
}
