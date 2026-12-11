// Package munitions charge le catalogue des calibres et munitions.
package munitions

import (
	"encoding/json"
	"fmt"

	"github.com/laurentpoirierfr/sniper/data"
	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

type Munition struct {
	ID        string  `json:"id"`
	Nom       string  `json:"nom"`
	MasseG    float64 `json:"masse_g"`
	VitesseMS float64 `json:"vitesse_ms"`
	BCG1      float64 `json:"bc_g1"`
	Note      string  `json:"note"`
	// Silencieux : la munition se tire avec un silencieux (le fusil VSS,
	// ou un modérateur pour les munitions subsoniques).
	Silencieux bool `json:"silencieux,omitempty"`
}

type Calibre struct {
	ID          string     `json:"id"`
	Nom         string     `json:"nom"`
	Origine     string     `json:"origine"`
	DiametreMM  float64    `json:"diametre_mm"`
	EtuiMM      float64    `json:"etui_mm"`     // longueur de l'étui
	LongueurMM  float64    `json:"longueur_mm"` // longueur totale de la cartouche
	CulotMM     float64    `json:"culot_mm"`    // diamètre de l'étui au culot
	TypeCulot   string     `json:"type_culot"`  // bourrelet, gorge ou ceinture
	Image       string     `json:"image"`       // illustration SVG en data URI base64
	ZeroM       float64    `json:"zero_m"`
	PorteeM     float64    `json:"portee_m"`
	Defaut      string     `json:"munition_defaut"`
	Description string     `json:"description"`
	Histoire    string     `json:"histoire"`
	EnJeu       string     `json:"en_jeu"`
	Armes       []string   `json:"armes"`
	Munitions   []Munition `json:"munitions"`
}

type Catalogue struct {
	Version  int       `json:"version"`
	Note     string    `json:"note"`
	Calibres []Calibre `json:"calibres"`
}

// Charger lit le catalogue embarqué dans le binaire.
func Charger() (*Catalogue, error) {
	var c Catalogue
	if err := json.Unmarshal(data.CalibresJSON, &c); err != nil {
		return nil, fmt.Errorf("calibres.json : %w", err)
	}
	return &c, nil
}

// Trouver renvoie un calibre et une munition par identifiant.
// Si munID est vide : munition_defaut du JSON, sinon la première listée.
func (c *Catalogue) Trouver(calID, munID string) (*Calibre, *Munition, error) {
	for i := range c.Calibres {
		cal := &c.Calibres[i]
		if cal.ID != calID {
			continue
		}
		if len(cal.Munitions) == 0 {
			return nil, nil, fmt.Errorf("calibre %s sans munition", calID)
		}
		if munID == "" {
			munID = cal.Defaut
		}
		if munID == "" {
			return cal, &cal.Munitions[0], nil
		}
		for j := range cal.Munitions {
			if cal.Munitions[j].ID == munID {
				return cal, &cal.Munitions[j], nil
			}
		}
		return nil, nil, fmt.Errorf("munition %q inconnue pour %s", munID, calID)
	}
	return nil, nil, fmt.Errorf("calibre %q inconnu", calID)
}

// Projectile convertit une munition en paramètres balistiques.
func (m *Munition) Projectile(cal *Calibre) balistique.Projectile {
	return balistique.Projectile{
		MasseKg:   m.MasseG / 1000,
		DiametreM: cal.DiametreMM / 1000,
		VitesseMS: m.VitesseMS,
		BCG1:      m.BCG1,
	}
}
