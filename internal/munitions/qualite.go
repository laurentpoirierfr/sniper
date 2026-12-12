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
	// SensibiliteMS : ce que la vitesse à la bouche gagne, en m/s, par
	// degré de la poudre au-dessus de 15 °C (et perd au-dessous) : 0,4 pour
	// une poudre de match peu sensible, 1 pour une poudre de guerre.
	SensibiliteMS float64
}

// TemperatureReference : la température de la poudre, en °C, à laquelle
// la munition a sa vitesse nominale.
const TemperatureReference = 15.0

// VitesseA renvoie la vitesse à la bouche, en m/s, de la munition m du
// calibre quand sa poudre est à tempC.
func (c *Calibre) VitesseA(m *Munition, tempC float64) float64 {
	return m.VitesseMS + c.Qualite(m).SensibiliteMS*(tempC-TemperatureReference)
}

// qualites : par calibre, puis par munition.
var qualites = map[string]map[string]Qualite{
	"22lr":    {"std": {1, 9, 0.5}, "sub": {1, 7, 0.5}, "hv": {1.3, 12, 0.6}},
	"9x39":    {"sp5": {1, 7, 0.8}},
	"545x39":  {"7n6": {1.6, 12, 0.9}},
	"762x39":  {"57n231": {1.6, 12, 0.9}},
	"762x54r": {"7n1": {1, 7, 0.8}, "lps": {1.6, 12, 1.0}, "7n14": {1, 6, 0.7}},
	"127x108": {"b32": {1.6, 12, 1.0}},
	"223rem":  {"m855": {1.6, 11, 0.9}, "77gr": {1, 5, 0.5}},
	"243win":  {"105gr": {1.3, 8, 0.6}},
	"65cm":    {"140eldm": {1, 5, 0.4}},
	"308win":  {"150": {1.3, 9, 0.7}, "168": {1, 6, 0.5}, "175": {1, 5, 0.4}, "sub200": {1.4, 8, 0.5}},
	"3006":    {"168": {1, 6, 0.6}},
	"300wm":   {"190": {1, 6, 0.6}},
	"338lm":   {"250": {1, 6, 0.5}, "300": {1, 5, 0.4}},
	"50bmg":   {"750": {1, 6, 0.6}},
}

// Qualite renvoie la qualité de la munition m du calibre (une munition
// standard, 1,3 et 8 m/s, si elle est inconnue).
func (c *Calibre) Qualite(m *Munition) Qualite {
	if q, ok := qualites[c.ID][m.ID]; ok {
		return q
	}
	return Qualite{1.3, 8, 0.7}
}
