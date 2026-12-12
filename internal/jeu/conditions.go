package jeu

import (
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Rafales : force des variations du vent.
type Rafales int

// Forces de rafales.
const (
	SansRafales Rafales = iota
	RafalesLegeres
	RafalesMoyennes
	RafalesFortes
)

// NomsRafales : libellés des forces de rafales.
var NomsRafales = []string{"aucune", "légères", "moyennes", "fortes"}

func (r Rafales) String() string {
	if r < 0 || int(r) >= len(NomsRafales) {
		return fmt.Sprintf("rafales(%d)", int(r))
	}
	return NomsRafales[r]
}

// Pluie : intensité de la pluie.
type Pluie int

// Intensités de pluie.
const (
	SansPluie Pluie = iota
	Bruine
	PluieModeree
	Averse
)

// NomsPluie : libellés des intensités de pluie.
var NomsPluie = []string{"aucune", "bruine", "pluie", "averse"}

func (p Pluie) String() string {
	if p < 0 || int(p) >= len(NomsPluie) {
		return fmt.Sprintf("pluie(%d)", int(p))
	}
	return NomsPluie[p]
}

// VisibiliteM renvoie la visibilité, en mètres : la distance à laquelle un
// objet sombre ne se distingue presque plus du fond (contraste de 5 %).
// Par temps sec, l'air de montagne porte au-delà de 40 km.
func (p Pluie) VisibiliteM() float64 {
	switch {
	case p <= SansPluie:
		return 40000
	case p == Bruine:
		return 4000
	case p == PluieModeree:
		return 1500
	default:
		return 600
	}
}

// Conditions : la météo et l'altitude du stand.
type Conditions struct {
	AltitudeM   float64
	TempC       float64
	HumiditePct float64
	VentMS      float64 // vent moyen
	// VentHeure : provenance du vent façon horloge, par rapport à la ligne de
	// tir du stand (3 = de la droite, 12 = de face, 6 = de dos).
	VentHeure float64
	Rafales   Rafales
	// Pluie : elle réduit la visibilité et sature l'air d'eau. Les gouttes
	// elles-mêmes ne dévient pas la balle de façon mesurable.
	Pluie Pluie
	// Neige : le sol est enneigé. Sous 1 °C, la pluie tombe en neige.
	Neige bool
	// Nuit : une nuit sans lune ; seules les lampes éclairent.
	Nuit bool
}

// Mirage renvoie la force du mirage, de 0 à 1 : l'air chauffé par le sol
// ondule. Il croît avec la température ; la pluie et la neige au sol
// l'effacent, un vent fort l'aplatit (au-delà de 6 m/s, il ne bout plus).
func (c Conditions) Mirage() float64 {
	if c.Pluie > SansPluie || c.Neige || c.Nuit {
		return 0
	}
	chaleur := math.Max(0, math.Min(1, (c.TempC-2)/30))
	vent := 1 - 0.75*math.Min(1, c.VentMS/6)
	return chaleur * vent
}

// NeigeQuiTombe dit si les précipitations sont de la neige.
func (c Conditions) NeigeQuiTombe() bool { return c.Pluie > SansPluie && c.TempC <= 1 }

// Atmosphere renvoie l'atmosphère correspondante. Sous la pluie, l'air est
// saturé : l'humidité est de 100 %.
func (c Conditions) Atmosphere() balistique.Atmosphere {
	return balistique.Atmosphere{AltitudeM: c.AltitudeM, TempC: c.TempC, HumiditePct: c.Humidite()}
}

// Humidite renvoie l'humidité relative effective, en %.
func (c Conditions) Humidite() float64 {
	if c.Pluie > SansPluie {
		return 100
	}
	return c.HumiditePct
}

// vent renvoie le vent d'un stand dont la ligne de tir suit l'azimut donné.
func (c Conditions) vent(azimutTir float64) Vent {
	ampl := []float64{0, 0.15, 0.35, 0.6}
	tour := []float64{0, 10, 25, 45}
	r := max(0, min(int(c.Rafales), len(ampl)-1))
	return Vent{
		VitesseMS:     c.VentMS,
		ProvenanceDeg: math.Mod(azimutTir+c.VentHeure*30, 360),
		Rafales:       ampl[r],
		Tournant:      tour[r],
	}
}

// Prereglage : des conditions types, avec leur nom.
type Prereglage struct {
	Nom        string
	Conditions Conditions
}

// Prereglages : quelques situations du jeu et de référence.
var Prereglages = []Prereglage{
	{"Darra-ye Sang en automne", Conditions{AltitudeM: 2200, TempC: 18, HumiditePct: 25, VentMS: 4, VentHeure: 2.33, Rafales: RafalesMoyennes}},
	{"Niveau de la mer, air calme", Conditions{AltitudeM: 0, TempC: 15, HumiditePct: 0, VentMS: 0, VentHeure: 3}},
	{"Le col en hiver", Conditions{AltitudeM: 3400, TempC: -12, HumiditePct: 60, VentMS: 7, VentHeure: 9, Rafales: RafalesFortes, Neige: true}},
	{"Plaine en été", Conditions{AltitudeM: 300, TempC: 40, HumiditePct: 15, VentMS: 2.5, VentHeure: 4, Rafales: RafalesLegeres}},
	{"Tempête de neige", Conditions{AltitudeM: 3000, TempC: -6, HumiditePct: 100, VentMS: 6, VentHeure: 10, Rafales: RafalesFortes, Pluie: PluieModeree, Neige: true}},
	{"Averse de printemps", Conditions{AltitudeM: 1800, TempC: 9, HumiditePct: 100, VentMS: 5, VentHeure: 1, Rafales: RafalesFortes, Pluie: Averse}},
}

// ConditionsStand : les conditions par défaut des stands.
var ConditionsStand = Prereglages[0].Conditions
