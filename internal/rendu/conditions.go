package rendu

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// reglage : une valeur réglable par des boutons − et +, ou à la molette.
type reglage struct {
	nom    string
	valeur func(c *jeu.Conditions) string
	detail func(c *jeu.Conditions) string // précision sous la valeur, ou nil
	pas    func(c *jeu.Conditions, sens int)
}

func borne(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// arrondi évite les 0,30000000000000004 en accumulant les pas.
func arrondi(v, pas float64) float64 { return math.Round(v/pas) * pas }

var reglagesMeteo = []reglage{
	{
		nom:    "Altitude",
		valeur: func(c *jeu.Conditions) string { return milliers(c.AltitudeM) + " m" },
		pas: func(c *jeu.Conditions, s int) {
			c.AltitudeM = borne(arrondi(c.AltitudeM+float64(s)*100, 100), 0, 4500)
		},
	},
	{
		nom:    "Température",
		valeur: func(c *jeu.Conditions) string { return fmt.Sprintf("%.0f °C", c.TempC) },
		pas:    func(c *jeu.Conditions, s int) { c.TempC = borne(arrondi(c.TempC+float64(s), 1), -25, 45) },
	},
	{
		nom:    "Humidité",
		valeur: func(c *jeu.Conditions) string { return fmt.Sprintf("%.0f %%", c.Humidite()) },
		detail: func(c *jeu.Conditions) string {
			if c.Pluie > jeu.SansPluie {
				return "air saturé par la pluie"
			}
			return ""
		},
		pas: func(c *jeu.Conditions, s int) {
			c.HumiditePct = borne(arrondi(c.HumiditePct+float64(s)*5, 5), 0, 100)
		},
	},
	{
		nom:    "Vent moyen",
		valeur: func(c *jeu.Conditions) string { return virgule("%.1f", c.VentMS) + " m/s" },
		detail: func(c *jeu.Conditions) string { return virgule("%.0f", c.VentMS*3.6) + " km/h" },
		pas:    func(c *jeu.Conditions, s int) { c.VentMS = borne(arrondi(c.VentMS+float64(s)*0.5, 0.5), 0, 15) },
	},
	{
		nom: "Vent venant de",
		valeur: func(c *jeu.Conditions) string {
			h := int(c.VentHeure)
			m := int(math.Round((c.VentHeure - float64(h)) * 60))
			if m == 60 {
				h, m = h+1, 0
			}
			if h == 0 {
				h = 12
			}
			return fmt.Sprintf("%d h %02d", h, m)
		},
		detail: func(c *jeu.Conditions) string { return cote(c.VentHeure) },
		pas: func(c *jeu.Conditions, s int) {
			h := math.Mod(arrondi(c.VentHeure+float64(s)*0.5, 0.5), 12)
			if h <= 0 {
				h += 12
			}
			c.VentHeure = h
		},
	},
	{
		nom:    "Rafales",
		valeur: func(c *jeu.Conditions) string { return c.Rafales.String() },
		pas: func(c *jeu.Conditions, s int) {
			n := len(jeu.NomsRafales)
			c.Rafales = jeu.Rafales((int(c.Rafales) + s + n) % n)
		},
	},
	{
		nom: "Sol",
		valeur: func(c *jeu.Conditions) string {
			if c.Neige {
				return "enneigé"
			}
			return "sec"
		},
		pas: func(c *jeu.Conditions, _ int) { c.Neige = !c.Neige },
	},
	{
		nom:    "Pluie",
		valeur: func(c *jeu.Conditions) string { return c.Pluie.String() },
		detail: func(c *jeu.Conditions) string {
			if c.Pluie <= jeu.SansPluie {
				return ""
			}
			v := "visibilité " + milliers(c.Pluie.VisibiliteM()) + " m"
			if c.NeigeQuiTombe() {
				v = "en neige · " + v
			}
			return v
		},
		pas: func(c *jeu.Conditions, s int) {
			n := len(jeu.NomsPluie)
			c.Pluie = jeu.Pluie((int(c.Pluie) + s + n) % n)
		},
	},
}

// cote décrit d'où vient le vent pour le tireur.
func cote(h float64) string {
	switch a := math.Mod(h, 12); {
	case a <= 0.5 || a >= 11.5:
		return "de face"
	case a < 2:
		return "de face, de la droite"
	case a <= 4:
		return "de la droite"
	case a < 5.5:
		return "de dos, de la droite"
	case a <= 6.5:
		return "de dos"
	case a < 8:
		return "de dos, de la gauche"
	case a <= 10:
		return "de la gauche"
	default:
		return "de face, de la gauche"
	}
}

// milliers écrit un entier avec une espace entre les milliers : 2 200.
func milliers(v float64) string {
	s := fmt.Sprintf("%.0f", v)
	if len(s) > 3 {
		s = s[:len(s)-3] + " " + s[len(s)-3:]
	}
	return s
}

// repetition : un bouton maintenu répète son action.
type repetition struct {
	cible   int // indice du bouton maintenu (sens inclus), -1 si aucun
	depuis  float64
	suivant float64
}

// bandeConditions dessine les réglages de la météo et de l'altitude et
// traite la souris ; actif est faux quand une liste déroulante est ouverte.
func (e *ecranMenu) bandeConditions(t texte, r rl.Rectangle, actif bool) {
	c := &e.conditions
	souris := rl.GetMousePosition()
	maintenant := rl.GetTime()
	rl.DrawRectangleRounded(r, 0.08, 8, rl.Fade(papier, 0.1))
	t.encre("Conditions", r.X+16, r.Y+10, 16, papier)

	// Les six réglages, côte à côte.
	n := float32(len(reglagesMeteo))
	larg := (r.Width - 32 - (n-1)*12) / n
	maintenu := -1
	for i, rg := range reglagesMeteo {
		x := r.X + 16 + float32(i)*(larg+12)
		boite := rl.NewRectangle(x, r.Y+52, larg, 34)
		t.encre(rg.nom, x, r.Y+32, 14, rl.Fade(papier, 0.65))
		rl.DrawRectangleRounded(boite, 0.15, 6, papier)
		moins := rl.NewRectangle(boite.X, boite.Y, 30, boite.Height)
		plus := rl.NewRectangle(boite.X+boite.Width-30, boite.Y, 30, boite.Height)
		for k, b := range []rl.Rectangle{moins, plus} {
			fond := rl.NewColor(214, 200, 170, 255)
			if actif && rl.CheckCollisionPointRec(souris, b) {
				fond = rl.NewColor(196, 178, 140, 255)
				if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
					maintenu = 2*i + k
				}
			}
			rl.DrawRectangleRec(b, fond)
		}
		t.encre("−", moins.X+9, moins.Y+5, 22, encre)
		t.encre("+", plus.X+9, plus.Y+5, 22, encre)
		v := rg.valeur(c)
		t.encre(v, boite.X+(boite.Width-t.largeur(v, 17))/2, boite.Y+8, 17, encre)
		if rg.detail != nil {
			d := rg.detail(c)
			t.encre(d, x+(larg-t.largeur(d, 13))/2, boite.Y+boite.Height+4, 13, rl.Fade(papier, 0.6))
		}
		if actif && rl.CheckCollisionPointRec(souris, boite) {
			if w := rl.GetMouseWheelMove(); w != 0 {
				rg.pas(c, int(math.Copysign(1, float64(w))))
			}
		}
	}
	// Clic, puis répétition tant que le bouton reste enfoncé.
	if maintenu >= 0 {
		if maintenu != e.repete.cible {
			e.repete = repetition{cible: maintenu, depuis: maintenant, suivant: maintenant + 0.4}
			reglagesMeteo[maintenu/2].pas(c, 2*(maintenu%2)-1)
		} else if maintenant >= e.repete.suivant {
			e.repete.suivant = maintenant + 0.07
			reglagesMeteo[maintenu/2].pas(c, 2*(maintenu%2)-1)
		}
	} else {
		e.repete.cible = -1
	}

	// Préréglages et densité de l'air qui en résulte.
	x := r.X + 130
	for _, pr := range jeu.Prereglages {
		lw := t.largeur(pr.Nom, 14) + 20
		b := rl.NewRectangle(x, r.Y+7, lw, 22)
		fond := rl.Fade(papier, 0.15)
		if pr.Conditions == *c {
			fond = rl.Fade(papier, 0.35)
		}
		if actif && rl.CheckCollisionPointRec(souris, b) {
			fond = rl.Fade(papier, 0.3)
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				*c = pr.Conditions
			}
		}
		rl.DrawRectangleRounded(b, 0.4, 6, fond)
		t.encre(pr.Nom, x+10, r.Y+10, 14, papier)
		x += lw + 8
	}
	atmo := c.Atmosphere()
	ref := balistique.Standard().Densite()
	info := fmt.Sprintf("Air : %s kg/m³, soit %.0f %% de la densité au niveau de la mer · vitesse du son : %.0f m/s",
		virgule("%.3f", atmo.Densite()), 100*atmo.Densite()/ref, atmo.VitesseSon())
	// Sous la bande, au-dessus de l'aide.
	t.ecrire(info, r.X, r.Y+r.Height+14, 16, rl.Fade(papier, 0.8))
}
