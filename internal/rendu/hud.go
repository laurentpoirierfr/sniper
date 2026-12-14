package rendu

import (
	"fmt"
	"math"
	"os"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// texte : police avec les accents français.
type texte struct{ police rl.Font }

var policesSysteme = []string{
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
	"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
	"/usr/share/fonts/TTF/DejaVuSans.ttf",
}

func chargerPolice() texte {
	var runes []rune
	for r := rune(32); r < 256; r++ {
		runes = append(runes, r)
	}
	runes = append(runes, 'œ', 'Œ', '’', '…', '−', '—', '·', '×', '±', '→', '←', '↑', '↓', '«', '»', '✓', '○')
	for _, f := range policesSysteme {
		if _, err := os.Stat(f); err == nil {
			p := rl.LoadFontEx(f, 40, runes)
			rl.SetTextureFilter(p.Texture, rl.FilterBilinear)
			return texte{p}
		}
	}
	return texte{rl.GetFontDefault()}
}

func (t texte) ecrire(s string, x, y, taille float32, c rl.Color) {
	rl.DrawTextEx(t.police, s, rl.NewVector2(x+1, y+1), taille, 1, rl.Fade(rl.Black, 0.6))
	rl.DrawTextEx(t.police, s, rl.NewVector2(x, y), taille, 1, c)
}

func (t texte) largeur(s string, taille float32) float32 {
	return rl.MeasureTextEx(t.police, s, taille, 1).X
}

// virgule : nombre à la française.
func virgule(format string, v float64) string {
	s := strings.ReplaceAll(fmt.Sprintf(format, v), ".", ",")
	// Une valeur qui s'arrondit à zéro ne garde pas son signe : pas de « -0,0 ».
	if strings.HasPrefix(s, "-") && strings.Trim(s, "-0,") == "" {
		s = s[1:]
	}
	return s
}

// --- Réticule ---------------------------------------------------------------

// dessinerReticule dessine le réticule d'une lunette centré en (cx, cy) ;
// pxMrad : pixels par mrad au grossissement courant ; chevrons : visées des
// petits chevrons de longue distance, en mrad sous le centre ; eclairage :
// intensité des parties éclairées, de 0 (éteintes, gravées en noir) à 5.
func dessinerReticule(l *optiques.Lunette, chevrons []float64, cx, cy, pxMrad float32, eclairage int) {
	m := func(x, y float64) rl.Vector2 { return rl.NewVector2(cx+float32(x)*pxMrad, cy+float32(y)*pxMrad) }
	noir := rl.NewColor(15, 15, 15, 255)
	eclaire := noir
	if l.Eclairage && eclairage > 0 {
		f := float64(eclairage) / 5
		eclaire = melange(rl.NewColor(110, 18, 14, 255), rl.NewColor(255, 64, 40, 255), f)
	}
	trait := func(a, b rl.Vector2, epaisseur float32, c rl.Color) { rl.DrawLineEx(a, b, epaisseur, c) }
	chevron := func(y, demi float64, ep float32) {
		trait(m(-demi, y+demi*1.4), m(0, y), ep, eclaire)
		trait(m(0, y), m(demi, y+demi*1.4), ep, eclaire)
	}
	// Les traits fins d'une vraie lunette font quelques centièmes de mrad :
	// plus épais, ils masquent la cible au loin.
	fin := float32(math.Max(1, float64(pxMrad)*0.05))

	switch l.Reticule.Type {
	case "pointe":
		rl.DrawTriangle(m(0, 0), m(-0.9, 80), m(0.9, 80), noir)
		trait(m(-80, 0), m(-6, 0), float32(math.Max(2, float64(pxMrad)*0.9)), noir)
		trait(m(6, 0), m(80, 0), float32(math.Max(2, float64(pxMrad)*0.9)), noir)
	case "chevrons":
		chevron(0, 2, float32(math.Max(1.5, float64(pxMrad)*0.35)))
		for _, d := range chevrons {
			chevron(d, 1.2, float32(math.Max(1, float64(pxMrad)*0.22)))
		}
		mil := balistique.MilliemeRusse
		trait(m(-10*mil, 0), m(-mil, 0), fin, noir)
		trait(m(mil, 0), m(10*mil, 0), fin, noir)
		for i := 1; i <= 10; i++ {
			l := 1.2
			if i%5 == 0 {
				l = 2.4
			}
			for _, s := range []float64{-1, 1} {
				x := s * float64(i) * mil
				trait(m(x, 0), m(x, -l), fin, noir)
			}
		}
		if l.Reticule.Telemetre != "" {
			x0, x1, y0 := -36.0, -9.0, 27.0
			prec := m(x0, y0-1700.0/200)
			for d := 225.0; d <= 1000; d += 25 {
				q := m(x0+(d-200)/800*(x1-x0), y0-1700/d)
				trait(prec, q, fin, noir)
				prec = q
			}
			trait(m(x0, y0), m(x1, y0), fin, noir)
			if l.Reticule.Telemetre == "masque" {
				trait(m(x0-2, y0-2), m(x1+2, y0-4), pxMrad*2.2, rl.Fade(rl.NewColor(31, 47, 107, 255), 0.9))
			}
		}
	case "grille":
		trait(m(-200, 0), m(200, 0), fin, noir)
		trait(m(0, -200), m(0, 200), fin, noir)
		for i := 1; i <= 100; i++ {
			v := float64(i) * 0.2
			l := 0.25
			if i%5 == 0 {
				l = 0.6
			} else if i < 5 {
				continue // centre dégagé : la cible visée n'est pas hachée
			}
			for _, s := range []float64{-1, 1} {
				trait(m(s*v, -l), m(s*v, l), fin, noir)
				trait(m(-l, s*v), m(l, s*v), fin, noir)
			}
		}
		for ligne := 1; ligne <= 10; ligne++ {
			for j := -min(ligne, 6); j <= min(ligne, 6); j++ {
				if j != 0 {
					rl.DrawCircleV(m(float64(j), float64(ligne)), float32(math.Max(1, float64(pxMrad)*0.07)), eclaire)
				}
			}
		}
		rl.DrawCircleV(m(0, 0), float32(math.Max(1.2, float64(pxMrad)*0.06)), eclaire)
	case "mil-dot":
		trait(m(-5, 0), m(5, 0), fin, noir)
		trait(m(0, -5), m(0, 5), fin, noir)
		gros := float32(math.Max(3, float64(pxMrad)*0.5))
		trait(m(-200, 0), m(-5, 0), gros, noir)
		trait(m(5, 0), m(200, 0), gros, noir)
		trait(m(0, -200), m(0, -5), gros, noir)
		trait(m(0, 5), m(0, 200), gros, noir)
		for i := 1; i <= 4; i++ {
			v := float64(i)
			for _, q := range [][2]float64{{v, 0}, {-v, 0}, {0, v}, {0, -v}} {
				rl.DrawCircleV(m(q[0], q[1]), pxMrad*0.125, noir)
			}
		}
	}
}

// masqueLunette : tout est noir autour du champ circulaire, avec un léger vignettage.
// ombreOeil : quand l'œil n'est pas centré derrière l'oculaire, une ombre
// en croissant envahit le bord du champ du côté opposé.
func ombreOeil(droite, haut float64) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	r := h / 2 * 0.97
	c := rl.NewVector2(w/2-float32(droite)*r*0.12, h/2+float32(haut)*r*0.12)
	rl.DrawRing(c, r, r*2, 0, 360, 96, rl.Fade(rl.Black, 0.9))
	rl.DrawRing(c, r*0.95, r, 0, 360, 96, rl.Fade(rl.Black, 0.35))
}

func masqueLunette() {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	c := rl.NewVector2(w/2, h/2)
	r := h / 2 * 0.97
	rl.DrawRing(c, r, w+h, 0, 360, 128, rl.Black)
	for k := range 6 {
		e := float32(k) * r * 0.012
		rl.DrawRing(c, r-e-r*0.012, r-e, 0, 360, 128, rl.Fade(rl.Black, 0.12))
	}
}

// --- Informations -----------------------------------------------------------

func (t texte) panneau(x, y float32, lignes []string, taille float32) {
	larg := float32(0)
	for _, l := range lignes {
		larg = max(larg, t.largeur(l, taille))
	}
	rl.DrawRectangleRounded(rl.NewRectangle(x-10, y-8, larg+20, float32(len(lignes))*taille*1.3+12), 0.08, 6, rl.Fade(rl.Black, 0.45))
	for i, l := range lignes {
		t.ecrire(l, x, y+float32(i)*taille*1.3, taille, rl.NewColor(235, 232, 220, 255))
	}
}

func reglages(p *jeu.Partie) []string {
	var hausse string
	elev := p.ElevationMrad()
	if math.Abs(elev) < 0.05 {
		elev = 0 // pas de « −0,0 »
	}
	if p.Tambour != nil {
		hausse = fmt.Sprintf("Hausse : repère %s (%.0f m), %s mrad", virgule("%.2f", p.PositionTambour), p.DistanceTambour(), virgule("%.1f", elev))
	} else {
		hausse = fmt.Sprintf("Hausse : %s, %s mrad", clics(int(p.PositionTambour)), virgule("%.1f", elev))
	}
	cote := "à droite"
	if p.ClicsDerive < 0 {
		cote = "à gauche"
	}
	derive := "Dérive : au zéro"
	if p.ClicsDerive != 0 {
		derive = fmt.Sprintf("Dérive : %s %s, %s mrad", clics(abs(p.ClicsDerive)), cote, virgule("%.2f", math.Abs(p.DeriveMrad())))
	}
	optique := fmt.Sprintf("Parallaxe : fixe, %s m", milliers(p.MiseAuPoint))
	if p.Lunette.Parallaxe.Reglable {
		d := milliers(p.MiseAuPoint) + " m"
		if math.IsInf(p.MiseAuPoint, 1) {
			d = "infini"
		}
		optique = "Parallaxe : " + d
	}
	if p.Lunette.Eclairage {
		e := "éteint"
		if p.Eclairage > 0 {
			e = fmt.Sprintf("%d/5", p.Eclairage)
		}
		optique += " · éclairage " + e
	}
	// Le canon : froid ou chaud, propre ou encrassé.
	if p.Chauffe {
		etat := "canon froid"
		if !p.Froid() {
			etat = fmt.Sprintf("canon +%.0f °C", p.Excedent())
		}
		switch {
		case p.CoupsDepuisNettoyage == 0:
			etat += ", propre"
		case p.Encrassement() > 0:
			etat += fmt.Sprintf(", encrassé (%d coups)", p.CoupsDepuisNettoyage)
		}
		optique += " · " + etat
	}
	return []string{
		fmt.Sprintf("%s %s · %s", p.Calibre.Nom, p.Munition.Nom, p.Lunette.Nom),
		hausse, derive, optique,
	}
}

// clics écrit un nombre de clics, au singulier jusqu'à 1.
func clics(n int) string {
	if n <= 1 {
		return fmt.Sprintf("%d clic", n)
	}
	return fmt.Sprintf("%d clics", n)
}

// texteReglage décrit un réglage dans les unités de la lunette.
func texteReglage(p *jeu.Partie, r jeu.Reglage) string {
	var h string
	if p.Tambour != nil {
		h = fmt.Sprintf("tambour au repère %s (%s mrad)", virgule("%.2f", r.Hausse), virgule("%.1f", r.HausseMrad))
	} else {
		h = fmt.Sprintf("hausse %s (%s mrad)", clics(int(r.Hausse)), virgule("%.1f", r.HausseMrad))
	}
	d := "dérive au zéro"
	if r.ClicsDerive != 0 {
		cote := "à droite"
		if r.ClicsDerive < 0 {
			cote = "à gauche"
		}
		d = fmt.Sprintf("dérive %s %s", clics(abs(r.ClicsDerive)), cote)
	}
	s := h + ", " + d
	if r.HorsPlage {
		s += " (au-delà de la lunette)"
	}
	return s
}

// lignesConseil : le réglage conseillé pour la plaque visée, et la
// correction tirée du dernier tir sur elle.
func lignesConseil(p *jeu.Partie) []string {
	c, ok := p.Conseiller()
	if !ok {
		return nil
	}
	titre := "Conseil (R) : "
	if p.TableMer {
		titre = "Table de Lina (R) : "
	}
	if p.ConseilPoste {
		titre = "Conseil du poste (R) : "
	}
	l := []string{titre + texteReglage(p, c.Reglage)}
	if c.Correction != nil {
		l = append(l, "Après le dernier tir (T) : "+texteReglage(p, *c.Correction))
	}
	return l
}

func lignesVent(p *jeu.Partie) string {
	v, prov := p.Vent.Au(p.Temps)
	h := p.HeureVent(prov)
	heures := int(h)
	minutes := int(math.Round((h-float64(heures))*60/15) * 15)
	if minutes == 60 {
		heures, minutes = heures+1, 0
	}
	if heures > 12 {
		heures -= 12
	}
	return fmt.Sprintf("Vent : %s m/s, de %d h %02d", virgule("%.1f", v), heures, minutes)
}

// commandes : l'aide, avec ou sans les jumelles devant les yeux ;
// sansArme : au prologue, il n'y a que les jumelles.
func commandes(jumelles, sansArme bool) []string {
	if jumelles {
		retour, choix := "J : baisser les jumelles · clic droit : la lunette", "R : réglage conseillé pour la plaque visée"
		if sansArme {
			retour, choix = "clic droit : jumelles", "1, 2, 3 : la distance de ce qu'on mesure"
		}
		return []string{
			"Souris : regarder · " + retour,
			choix,
			"Maj : retenir son souffle",
			"V : aides (vent) · Tab : carnet · H : cette aide · Échap : retour",
		}
	}
	return []string{
		"Souris : viser · clic droit : lunette · clic gauche : tirer · J : jumelles",
		"↑ ↓ : hausse · ← → : dérive · molette : grossissement",
		"Maj : retenir son souffle · C : caméra qui suit la balle",
		"R : réglage conseillé · T : correction du dernier tir",
		"Page ↑ ↓ : parallaxe · L : éclairage du réticule · N : nettoyer",
		"V : aides (vent, cible visée) · Tab : carnet · H : cette aide · Échap : retour",
	}
}

func (t texte) jaugeSouffle(p *jeu.Partie, x, y float32) {
	t.ecrire("Souffle", x, y, 18, rl.NewColor(235, 232, 220, 255))
	rl.DrawRectangle(int32(x+80), int32(y+4), 160, 12, rl.Fade(rl.Black, 0.5))
	c := rl.NewColor(120, 190, 220, 255)
	if p.Souffle() < 0.2 {
		c = rl.NewColor(220, 90, 70, 255)
	}
	rl.DrawRectangle(int32(x+80), int32(y+4), int32(160*p.Souffle()), 12, c)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// champJumelles : le champ vertical des jumelles 8×30, en degrés.
const champJumelles = 7.0

// dessinerJumelles : les deux champs ronds des jumelles, qui se recouvrent,
// et leur échelle en millièmes (pxMrad pixels chacun) : une ligne graduée
// de −40 à +40, un trait par millième, plus long tous les cinq, chiffré
// tous les dix ; au milieu, une échelle verticale de 0 à 20 pour mesurer
// une hauteur, la base posée sur la ligne.
func dessinerJumelles(t texte, w, h, px float32) {
	encre := rl.NewColor(20, 20, 20, 230)
	cx, cy := w/2, h/2
	for k := -40; k <= 40; k++ {
		x := cx + float32(k)*px
		long := float32(3)
		switch {
		case k%10 == 0:
			long = 9
		case k%5 == 0:
			long = 6
		}
		rl.DrawLineEx(rl.NewVector2(x, cy), rl.NewVector2(x, cy-long), 1.2, encre)
		if k%10 == 0 && k != 0 {
			n := fmt.Sprint(abs(k))
			t.ecrireSansOmbre(n, x-t.largeur(n, 13)/2, cy+4, 13, encre)
		}
	}
	rl.DrawLineEx(rl.NewVector2(cx-40*px, cy), rl.NewVector2(cx+40*px, cy), 1.2, encre)
	rl.DrawLineEx(rl.NewVector2(cx, cy), rl.NewVector2(cx, cy-20*px), 1.2, encre)
	for k := 1; k <= 20; k++ {
		y := cy - float32(k)*px
		long := float32(3)
		if k%5 == 0 {
			long = 7
			n := fmt.Sprint(k)
			t.ecrireSansOmbre(n, cx-long-4-t.largeur(n, 13), y-7, 13, encre)
		}
		rl.DrawLineEx(rl.NewVector2(cx-long, y), rl.NewVector2(cx, y), 1.2, encre)
	}
	// Le masque : deux cercles de rayon r, écartés, qui se recouvrent ; on
	// noircit, ligne par ligne, ce qui est hors de leur réunion.
	r := h * 0.47
	ecart := r * 0.62
	for y := float32(0); y < h; y += 2 {
		dy := y + 1 - cy
		if dy*dy >= r*r {
			rl.DrawRectangle(0, int32(y), int32(w), 2, rl.Black)
			continue
		}
		d := float32(math.Sqrt(float64(r*r - dy*dy)))
		g, dr := cx-ecart-d, cx+ecart+d
		rl.DrawRectangle(0, int32(y), int32(g), 2, rl.Black)
		rl.DrawRectangle(int32(dr), int32(y), int32(w-dr)+1, 2, rl.Black)
	}
}

// ecrireSansOmbre : un texte gravé dans le réticule, sans ombre portée.
func (t texte) ecrireSansOmbre(s string, x, y, taille float32, c rl.Color) {
	rl.DrawTextEx(t.police, s, rl.NewVector2(x, y), taille, 1, c)
}
