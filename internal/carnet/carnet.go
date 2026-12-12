// Paquet carnet : le carnet de tir qui se garde d'une partie à l'autre.
// Il note chaque tir avec l'arme, la lunette, les conditions et le
// réglage, et en tire pour chaque arme les données de tir : la hausse qui
// a touché à chaque distance. Le joueur y ajoute ses notes ; les pages de
// Grigori, elles, sont écrites d'avance.
package carnet

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Tir : une ligne du carnet.
type Tir struct {
	Date     time.Time `json:"date"`
	Stand    string    `json:"stand"`
	Calibre  string    `json:"calibre"`
	Munition string    `json:"munition"`
	Lunette  string    `json:"lunette"`
	Cible    string    `json:"cible"`
	Distance float64   `json:"distance_m"`
	AngleDeg float64   `json:"angle_deg"` // angle de tir, + vers le haut
	// Conditions.
	AltitudeM float64 `json:"altitude_m"`
	TempC     float64 `json:"temp_c"`
	VentMS    float64 `json:"vent_ms"`
	VentHeure float64 `json:"vent_heure"`
	// Réglage : position du tambour ou clics, et ce qu'ils valent en mrad.
	Hausse      float64 `json:"hausse"`
	HausseMrad  float64 `json:"hausse_mrad"`
	ClicsDerive int     `json:"clics_derive"`
	DeriveMrad  float64 `json:"derive_mrad"`
	// Résultat : écart dans le plan de la cible, en m (+ = à droite, en haut).
	Touche      bool    `json:"touche"`
	Ecart       bool    `json:"ecart"`
	EcartDroite float64 `json:"ecart_droite_m,omitempty"`
	EcartHaut   float64 `json:"ecart_haut_m,omitempty"`
}

// Arme : calibre, munition et lunette, la clé des données de tir.
func (t Tir) Arme() string { return t.Calibre + "/" + t.Munition + "/" + t.Lunette }

// Note : une annotation du joueur.
type Note struct {
	Date  time.Time `json:"date"`
	Texte string    `json:"texte"`
}

// Resultat : ce que le carnet garde d'une mission.
type Resultat struct {
	Reussie bool      `json:"reussie"`
	Essais  int       `json:"essais"`
	Coups   int       `json:"coups,omitempty"` // le moins de cartouches pour la réussir
	Date    time.Time `json:"date"`
	// Fin : pour une mission à choix, la fin de la dernière réussite.
	Fin string `json:"fin,omitempty"`
}

// Carnet : tout ce qui se garde.
type Carnet struct {
	Tirs     []Tir               `json:"tirs"`
	Notes    []Note              `json:"notes"`
	Missions map[string]Resultat `json:"missions,omitempty"`
	// chemin du fichier ; vide : rien n'est enregistré.
	chemin string
}

// Chemin renvoie l'emplacement par défaut du carnet, dans le dossier de
// configuration de l'utilisateur.
func Chemin() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "volkov", "carnet.json"), nil
}

// Ouvrir lit le carnet du fichier, ou en commence un s'il n'existe pas.
// Avec un chemin vide, le carnet vit le temps de la partie.
func Ouvrir(chemin string) (*Carnet, error) {
	c := &Carnet{chemin: chemin}
	if chemin == "" {
		return c, nil
	}
	b, err := os.ReadFile(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, fmt.Errorf("carnet %s illisible : %w", chemin, err)
	}
	return c, nil
}

// Enregistrer écrit le carnet, d'un coup : un fichier temporaire renommé.
func (c *Carnet) Enregistrer() error {
	if c.chemin == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.chemin), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.chemin + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.chemin)
}

// Noter ajoute un tir et enregistre.
func (c *Carnet) Noter(t Tir) error {
	c.Tirs = append(c.Tirs, t)
	return c.Enregistrer()
}

// Annoter ajoute une note et enregistre.
func (c *Carnet) Annoter(texte string, quand time.Time) error {
	c.Notes = append(c.Notes, Note{Date: quand, Texte: texte})
	return c.Enregistrer()
}

// Terminer note la fin d'une mission et enregistre : une réussite reste
// acquise, avec le moins de cartouches qu'il a fallu.
func (c *Carnet) Terminer(mission string, reussie bool, coups int, quand time.Time) error {
	if c.Missions == nil {
		c.Missions = map[string]Resultat{}
	}
	r := c.Missions[mission]
	r.Essais++
	r.Date = quand
	if reussie && (!r.Reussie || coups < r.Coups) {
		r.Coups = coups
	}
	r.Reussie = r.Reussie || reussie
	c.Missions[mission] = r
	return c.Enregistrer()
}

// NoterFin retient la fin choisie à la dernière réussite d'une mission à
// choix, et enregistre.
func (c *Carnet) NoterFin(mission, fin string) error {
	if c.Missions == nil {
		c.Missions = map[string]Resultat{}
	}
	r := c.Missions[mission]
	r.Fin = fin
	c.Missions[mission] = r
	return c.Enregistrer()
}

// Fins renvoie les fins retenues, par mission.
func (c *Carnet) Fins() map[string]string {
	f := map[string]string{}
	for m, r := range c.Missions {
		if r.Fin != "" {
			f[m] = r.Fin
		}
	}
	return f
}

// Fin renvoie la fin retenue pour une mission à choix ("" : aucune).
func (c *Carnet) Fin(mission string) string { return c.Missions[mission].Fin }

// Reussie dit si la mission a déjà été réussie.
func (c *Carnet) Reussie(mission string) bool { return c.Missions[mission].Reussie }

// Donnee : une ligne des données de tir d'une arme.
type Donnee struct {
	Distance   float64 // m, arrondie à 25 m
	HausseMrad float64 // moyenne des hausses qui ont touché, ramenées à plat
	Touches    int
	Tirs       int
}

// Donnees renvoie les données de tir d'une arme (voir Tir.Arme), par
// distance croissante : pour chaque distance, la hausse moyenne des tirs
// qui ont touché. Les tirs en pente sont ramenés à plat (divisés par le
// cosinus de l'angle), pour servir sur tous les stands.
func (c *Carnet) Donnees(arme string) []Donnee {
	par := map[float64]*Donnee{}
	for _, t := range c.Tirs {
		if t.Arme() != arme || t.Distance <= 0 {
			continue
		}
		d := math.Round(t.Distance/25) * 25
		l := par[d]
		if l == nil {
			l = &Donnee{Distance: d}
			par[d] = l
		}
		l.Tirs++
		if t.Touche {
			cos := math.Cos(t.AngleDeg * math.Pi / 180)
			l.HausseMrad = (l.HausseMrad*float64(l.Touches) + t.HausseMrad/cos) / float64(l.Touches+1)
			l.Touches++
		}
	}
	var res []Donnee
	for _, l := range par {
		res = append(res, *l)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Distance < res[j].Distance })
	return res
}
