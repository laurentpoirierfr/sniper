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
}

// Atmosphere renvoie l'atmosphère correspondante.
func (c Conditions) Atmosphere() balistique.Atmosphere {
	return balistique.Atmosphere{AltitudeM: c.AltitudeM, TempC: c.TempC, HumiditePct: c.HumiditePct}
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
	{"Le col en hiver", Conditions{AltitudeM: 3400, TempC: -12, HumiditePct: 60, VentMS: 7, VentHeure: 9, Rafales: RafalesFortes}},
	{"Plaine en été", Conditions{AltitudeM: 300, TempC: 40, HumiditePct: 15, VentMS: 2.5, VentHeure: 4, Rafales: RafalesLegeres}},
}

// ConditionsStand : les conditions par défaut des stands.
var ConditionsStand = Prereglages[0].Conditions
