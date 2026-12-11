// Package optiques charge le catalogue des lunettes et le convertit en
// réglages du moteur balistique (tourelles et tambours gradués en distances).
package optiques

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/laurentpoirierfr/sniper/data"
	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
)

// Types de réglage.
const (
	Tourelle = "tourelle" // graduée en angle (mrad, MOA, millièmes)
	Tambour  = "tambour"  // gradué en distances, pour une munition
)

// Reglage décrit un bouton de réglage de la lunette (hausse ou dérive).
type Reglage struct {
	Type string `json:"type"`

	// Tourelle : unité, valeur d'un clic et plage de chaque côté du zéro, dans cette unité.
	Unite string  `json:"unite,omitempty"`
	Clic  float64 `json:"clic,omitempty"`
	Plage float64 `json:"plage,omitempty"`

	// Tambour : un repère tous les PasM mètres, de 1 à Reperes, calculés pour une munition.
	PasM     float64 `json:"pas_m,omitempty"`
	Reperes  int     `json:"reperes,omitempty"`
	Calibre  string  `json:"calibre,omitempty"`
	Munition string  `json:"munition,omitempty"`
}

// Reticule décrit ce que l'on voit dans la lunette.
type Reticule struct {
	Type        string `json:"type"`
	Unite       string `json:"unite"`               // unité des graduations
	Telemetre   string `json:"telemetre,omitempty"` // courbe de distance : courbe, masque ou vide
	Description string `json:"description"`
}

// Lunette : une lunette du catalogue.
// Parallaxe : la distance à laquelle l'image de la cible se forme dans le
// plan du réticule. À une autre distance, le réticule semble bouger sur la
// cible quand l'œil n'est pas bien centré derrière l'oculaire.
type Parallaxe struct {
	Reglable  bool    `json:"reglable"`   // molette de mise au point
	DistanceM float64 `json:"distance_m"` // réglage d'usine, ou de départ si réglable
	MinM      float64 `json:"min_m"`      // plus courte distance de la molette
}

// ErreurParallaxeMrad renvoie le glissement apparent de l'image d'une cible
// à la distance d par rapport au réticule, pour une lunette mise au point à
// mise et un œil décentré de excentrage (0 = centré, ±1 = au bord de la
// pupille de sortie). Il vaut le rayon de l'objectif balayé par l'œil
// multiplié par l'écart de vergence 1/mise − 1/d, et change de sens de part
// et d'autre de la distance de mise au point.
func (l *Lunette) ErreurParallaxeMrad(mise, d, excentrage float64) float64 {
	r := l.ObjectifMM / 2000 // m
	if r == 0 {
		r = 0.012
	}
	return excentrage * r * (1/mise - 1/d) * 1000
}

type Lunette struct {
	ID          string    `json:"id"`
	Nom         string    `json:"nom"`
	Origine     string    `json:"origine"`
	Annee       int       `json:"annee"`
	Inventee    bool      `json:"inventee"` // n'existe que dans le jeu
	GrossMin    float64   `json:"grossissement_min"`
	GrossMax    float64   `json:"grossissement_max"`
	ObjectifMM  float64   `json:"objectif_mm"` // 0 = inconnu
	ChampDeg    float64   `json:"champ_deg"`   // champ de vision au grossissement minimal
	PlanFocal   string    `json:"plan_focal"`  // premier ou second ; vide si grossissement fixe
	Reticule    Reticule  `json:"reticule"`
	Hausse      Reglage   `json:"hausse"`
	Derive      Reglage   `json:"derive"`
	Eclairage   bool      `json:"eclairage"`
	Parallaxe   Parallaxe `json:"parallaxe"`
	Description string    `json:"description"`
	Histoire    string    `json:"histoire"`
	EnJeu       string    `json:"en_jeu"`
	Armes       []string  `json:"armes"`
	Image       string    `json:"image"` // illustration SVG du réticule en data URI base64
}

// Catalogue des lunettes.
type Catalogue struct {
	Version  int       `json:"version"`
	Note     string    `json:"note"`
	Lunettes []Lunette `json:"lunettes"`
}

// Charger lit le catalogue embarqué dans le binaire.
func Charger() (*Catalogue, error) {
	var c Catalogue
	if err := json.Unmarshal(data.LunettesJSON, &c); err != nil {
		return nil, fmt.Errorf("lunettes.json : %w", err)
	}
	return &c, nil
}

// Trouver renvoie une lunette par identifiant.
func (c *Catalogue) Trouver(id string) (*Lunette, error) {
	for i := range c.Lunettes {
		if c.Lunettes[i].ID == id {
			return &c.Lunettes[i], nil
		}
	}
	return nil, fmt.Errorf("lunette %q inconnue", id)
}

// UniteMrad renvoie la valeur en mrad d'une unité d'angle.
func UniteMrad(unite string) (float64, error) {
	switch unite {
	case "mrad":
		return 1, nil
	case "moa":
		return math.Pi / 180 / 60 * 1000, nil
	case "millieme":
		return balistique.MilliemeRusse, nil
	}
	return 0, fmt.Errorf("unité %q inconnue (mrad, moa ou millieme)", unite)
}

// Tourelle renvoie la tourelle du moteur pour un réglage de type tourelle.
func (r Reglage) Tourelle() (balistique.Tourelle, error) {
	if r.Type != Tourelle {
		return balistique.Tourelle{}, fmt.Errorf("réglage de type %q, pas une tourelle", r.Type)
	}
	u, err := UniteMrad(r.Unite)
	if err != nil {
		return balistique.Tourelle{}, err
	}
	return balistique.Tourelle{Nom: fmt.Sprintf("%g %s", r.Clic, r.Unite), ClicMrad: r.Clic * u}, nil
}

// PlageMrad renvoie l'amplitude du réglage de chaque côté du zéro, en mrad.
func (r Reglage) PlageMrad() (float64, error) {
	u, err := UniteMrad(r.Unite)
	return r.Plage * u, err
}

// TambourBDC calcule les repères d'un réglage de type tambour, pour la munition
// indiquée, une lunette à hauteurM au-dessus du canon et le zéro du calibre,
// au niveau de la mer.
func (r Reglage) TambourBDC(cat *munitions.Catalogue, hauteurM float64) (*balistique.TambourBDC, error) {
	if r.Type != Tambour {
		return nil, fmt.Errorf("réglage de type %q, pas un tambour", r.Type)
	}
	cal, mun, err := cat.Trouver(r.Calibre, r.Munition)
	if err != nil {
		return nil, err
	}
	arme := balistique.Arme{HauteurLunetteM: hauteurM, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	nom := fmt.Sprintf("%s %s", cal.Nom, mun.Nom)
	return balistique.NouveauTambourBDC(nom, mun.Projectile(cal), arme, r.Reperes, r.PasM)
}

// ViseesAuDela renvoie, pour un tambour, de combien viser sous le point visé
// (en mrad, à hausse maximale) pour les n distances qui suivent le dernier
// repère : ce sont les petits chevrons du réticule de la PSO-1.
func (r Reglage) ViseesAuDela(cat *munitions.Catalogue, n int) ([]float64, error) {
	tb, err := r.TambourBDC(cat, 0.05)
	if err != nil {
		return nil, err
	}
	cal, m, err := cat.Trouver(r.Calibre, r.Munition)
	if err != nil {
		return nil, err
	}
	arme := balistique.Arme{HauteurLunetteM: 0.05, ZeroM: cal.ZeroM, AtmoZero: balistique.Standard()}
	tir := balistique.Tir{Proj: m.Projectile(cal), Arme: arme, Atmo: arme.AtmoZero}
	pts, err := balistique.Simuler(tir, r.PasM, r.PasM*float64(r.Reperes+n))
	if err != nil {
		return nil, err
	}
	if len(pts) < r.Reperes+n {
		return nil, fmt.Errorf("munition trop courte pour %d chevrons au-delà du tambour", n)
	}
	dernier := tb.Elev[len(tb.Elev)-1]
	vis := make([]float64, n)
	for i, p := range pts[r.Reperes : r.Reperes+n] {
		vis[i] = -p.ChuteMrad - dernier
	}
	return vis, nil
}

// Verifier contrôle la cohérence d'une lunette avec le catalogue des munitions.
func (l *Lunette) Verifier(cat *munitions.Catalogue) error {
	var errs []error
	if l.GrossMin <= 0 || l.GrossMax < l.GrossMin {
		errs = append(errs, fmt.Errorf("grossissement %g-%g", l.GrossMin, l.GrossMax))
	}
	if l.GrossMax > l.GrossMin && l.PlanFocal != "premier" && l.PlanFocal != "second" {
		errs = append(errs, fmt.Errorf("plan focal %q : premier ou second attendu pour un grossissement variable", l.PlanFocal))
	}
	if _, err := UniteMrad(l.Reticule.Unite); err != nil {
		errs = append(errs, fmt.Errorf("réticule : %w", err))
	}
	if l.Derive.Type != Tourelle {
		errs = append(errs, errors.New("la dérive doit être une tourelle"))
	}
	for nom, r := range map[string]Reglage{"hausse": l.Hausse, "dérive": l.Derive} {
		switch r.Type {
		case Tourelle:
			if _, err := r.Tourelle(); err != nil {
				errs = append(errs, fmt.Errorf("%s : %w", nom, err))
			} else if r.Clic <= 0 || r.Plage <= 0 {
				errs = append(errs, fmt.Errorf("%s : clic et plage doivent être positifs", nom))
			}
		case Tambour:
			if r.PasM <= 0 || r.Reperes <= 0 {
				errs = append(errs, fmt.Errorf("%s : tambour sans pas ni repères", nom))
			} else if _, err := r.TambourBDC(cat, 0.05); err != nil {
				errs = append(errs, fmt.Errorf("%s : %w", nom, err))
			}
		default:
			errs = append(errs, fmt.Errorf("%s : type %q inconnu", nom, r.Type))
		}
	}
	if l.Histoire == "" || l.Description == "" || l.EnJeu == "" {
		errs = append(errs, errors.New("description, histoire ou en_jeu manquant"))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("lunette %s : %w", l.ID, err)
	}
	return nil
}
