package munitions

// Qualite : ce qu'une munition ajoute à la dispersion de l'arme.
type Qualite struct {
	// Facteur : ce qui multiplie le groupe de l'arme : 1 pour une munition
	// de match ou de tireur d'élite, celle avec laquelle se mesure l'arme ;
	// 1,3 pour une munition de chasse ou standard ; 1,6 pour la balle
	// ordinaire de mitrailleuse ou de fusil d'assaut.
	Facteur float64
	// EcartVitesseMS : l'écart type de la vitesse à la bouche, d'un coup à
	// l'autre (poudre, amorce, température) : 5 m/s pour une munition
	// chargée avec soin, 12 pour une munition de guerre ordinaire. Il
	// disperse en hauteur, d'autant plus que la cible est loin.
	EcartVitesseMS float64
}

// qualites : par calibre, puis par munition.
var qualites = map[string]map[string]Qualite{
	"22lr":    {"std": {1, 9}, "sub": {1, 7}, "hv": {1.3, 12}},
	"9x39":    {"sp5": {1, 7}},
	"545x39":  {"7n6": {1.6, 12}},
	"762x39":  {"57n231": {1.6, 12}},
	"762x54r": {"7n1": {1, 7}, "lps": {1.6, 12}, "7n14": {1, 6}},
	"127x108": {"b32": {1.6, 12}},
	"223rem":  {"m855": {1.6, 11}, "77gr": {1, 5}},
	"243win":  {"105gr": {1.3, 8}},
	"65cm":    {"140eldm": {1, 5}},
	"308win":  {"150": {1.3, 9}, "168": {1, 6}, "175": {1, 5}, "sub200": {1.4, 8}},
	"3006":    {"168": {1, 6}},
	"300wm":   {"190": {1, 6}},
	"338lm":   {"250": {1, 6}, "300": {1, 5}},
	"50bmg":   {"750": {1, 6}},
}

// Qualite renvoie la qualité de la munition m du calibre (une munition
// standard, 1,3 et 8 m/s, si elle est inconnue).
func (c *Calibre) Qualite(m *Munition) Qualite {
	if q, ok := qualites[c.ID][m.ID]; ok {
		return q
	}
	return Qualite{1.3, 8}
}
