package jeu

// TypeImmeuble : un modèle de bâtiment de la ville. Les modèles 3D
// (blender/immeubles.py) ont exactement ces dimensions : la balle bute sur
// la même boîte que celle qu'on voit, au balcon et au réservoir près.
type TypeImmeuble struct {
	Nom      string
	Longueur float64 // le long de x (vers le nord) sans rotation, en m
	Largeur  float64 // le long de z, en m
	Etages   int     // 3 m chacun
	Poids    int     // fréquence dans la ville
}

// Hauteur renvoie la hauteur du toit au-dessus du sol, en m.
func (t TypeImmeuble) Hauteur() float64 { return 3 * float64(t.Etages) }

// TypesImmeubles : la ville d'Afghanistan, des maisons basses en pisé
// aux barres et aux tours de béton de l'époque soviétique.
var TypesImmeubles = []TypeImmeuble{
	{"maison basse", 12, 10, 1, 4},
	{"maison à étage", 14, 12, 2, 4},
	{"petit immeuble", 20, 12, 3, 3},
	{"barre", 36, 12, 5, 2},
	{"immeuble", 18, 18, 6, 2},
	{"tour", 16, 16, 10, 1},
}

// TourDuTireur : 20 m de côté, 20 étages, le toit à 60 m.
var TourDuTireur = TypeImmeuble{"tour du tireur", 20, 20, 20, 0}

// tirerType choisit un type de bâtiment selon les poids, pour u dans [0, 1).
func tirerType(u float64) int {
	total := 0
	for _, t := range TypesImmeubles {
		total += t.Poids
	}
	x := u * float64(total)
	for i, t := range TypesImmeubles {
		x -= float64(t.Poids)
		if x < 0 {
			return i
		}
	}
	return len(TypesImmeubles) - 1
}
