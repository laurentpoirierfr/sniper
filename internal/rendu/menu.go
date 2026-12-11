package rendu

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/carnet"
	"github.com/laurentpoirierfr/sniper/internal/illustrations"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// Menu : l'écran de choix de l'arme et de la lunette, avant le stand d'exercice.
type Menu struct {
	Munitions *munitions.Catalogue
	Lunettes  *optiques.Catalogue
	Choix     jeu.OptionsStand // choix de départ
	// Fabrique prépare la partie choisie.
	Fabrique func(jeu.OptionsStand) (*jeu.Partie, error)
	// Page : la page ouverte au départ, PageChapitres ou PageExercice.
	Page int
}

// Couleurs de l'écran de choix, sobres comme un carnet.
var (
	papier     = rl.NewColor(236, 230, 214, 255)
	encre      = rl.NewColor(43, 40, 36, 255)
	encreDouce = rl.NewColor(96, 88, 78, 255)
	fondMenu   = rl.NewColor(52, 48, 42, 255)
	accent     = rl.NewColor(168, 64, 40, 255)
)

// liste : une liste déroulante.
type liste struct {
	titre    string
	rect     rl.Rectangle
	elements []string
	choisi   int
	ouverte  bool
	premier  int // premier élément visible quand la liste est longue
}

const visibles = 12 // éléments visibles d'une liste ouverte

func (l *liste) zoneOuverte() rl.Rectangle {
	n := min(len(l.elements), visibles)
	return rl.NewRectangle(l.rect.X, l.rect.Y+l.rect.Height+2, l.rect.Width, float32(n)*l.rect.Height)
}

// ecranMenu : l'état de l'écran de choix.
type ecranMenu struct {
	m                  *Menu
	calibres, mun, lun liste
	stand              liste
	chevrons           map[string][]float64
	bouton             rl.Rectangle
	erreur             string
	// Défilement des panneaux à la molette, et hauteur de leur contenu.
	defil, contenu [2]float32
	// Météo et altitude choisies, et bouton de réglage maintenu.
	conditions jeu.Conditions
	repete     repetition
	// La page ouverte, le chapitre choisi, et le carnet qui dit lesquels
	// sont réussis.
	page, chapitre int
	carnet         *carnet.Carnet
	// L'image de garde de la page des chapitres.
	garde, flou rl.Texture2D
	gardeOK     bool
}

func nouvelEcranMenu(m *Menu, c *carnet.Carnet) *ecranMenu {
	e := &ecranMenu{m: m, chevrons: map[string][]float64{}, page: m.Page, carnet: c}
	e.chapitre = e.premierAJouer()
	e.garde, e.flou, e.gardeOK = chargerGarde("lina.jpg")
	e.calibres.titre, e.mun.titre, e.lun.titre, e.stand.titre = "Calibre", "Munition", "Lunette", "Stand"
	for _, s := range jeu.Stands {
		e.stand.elements = append(e.stand.elements, s.Nom)
		if s.ID == m.Choix.Stand {
			e.stand.choisi = len(e.stand.elements) - 1
		}
	}
	for _, c := range m.Munitions.Calibres {
		e.calibres.elements = append(e.calibres.elements, c.Nom)
		if c.ID == m.Choix.Calibre {
			e.calibres.choisi = len(e.calibres.elements) - 1
		}
	}
	for _, l := range m.Lunettes.Lunettes {
		e.lun.elements = append(e.lun.elements, l.Nom)
		if l.ID == m.Choix.Lunette {
			e.lun.choisi = len(e.lun.elements) - 1
		}
	}
	e.majMunitions(m.Choix.Munition)
	e.conditions = jeu.Stands[e.stand.choisi].Conditions()
	if m.Choix.Conditions != nil {
		e.conditions = *m.Choix.Conditions
	}
	e.repete.cible = -1
	return e
}

func (e *ecranMenu) calibre() *munitions.Calibre { return &e.m.Munitions.Calibres[e.calibres.choisi] }
func (e *ecranMenu) munition() *munitions.Munition {
	return &e.calibre().Munitions[e.mun.choisi]
}
func (e *ecranMenu) lunette() *optiques.Lunette { return &e.m.Lunettes.Lunettes[e.lun.choisi] }

// majMunitions remplit la liste des munitions du calibre choisi.
func (e *ecranMenu) majMunitions(id string) {
	c := e.calibre()
	if id == "" {
		id = c.Defaut
	}
	e.mun.elements, e.mun.choisi, e.mun.premier = nil, 0, 0
	for i, m := range c.Munitions {
		e.mun.elements = append(e.mun.elements, m.Nom)
		if m.ID == id {
			e.mun.choisi = i
		}
	}
}

// Choix renvoie les options correspondant à la sélection.
func (e *ecranMenu) choix() jeu.OptionsStand {
	if e.page == PageChapitres {
		return jeu.Chapitres[e.chapitre].Options()
	}
	c := e.conditions
	return jeu.OptionsStand{Stand: jeu.Stands[e.stand.choisi].ID, Calibre: e.calibre().ID, Munition: e.munition().ID, Lunette: e.lunette().ID, Conditions: &c}
}

// mise en page, recalculée à chaque image (la fenêtre peut changer de taille).
func (e *ecranMenu) disposer(w, h float32) (gauche, droite, cond rl.Rectangle) {
	marge := float32(32)
	col := (w - 3*marge) / 2
	e.calibres.rect = rl.NewRectangle(marge, 112, col*0.58, 34)
	e.mun.rect = rl.NewRectangle(marge+col*0.58+12, 112, col*0.42-12, 34)
	e.lun.rect = rl.NewRectangle(2*marge+col, 112, col, 34)
	e.stand.rect = rl.NewRectangle(2*marge+col, 40, col, 34)
	e.bouton = rl.NewRectangle(w-marge-260, h-72, 260, 46)
	gauche = rl.NewRectangle(marge, 160, col, h-160-218)
	droite = rl.NewRectangle(2*marge+col, 160, col, h-160-218)
	cond = rl.NewRectangle(marge, h-206, w-2*marge, 120)
	return gauche, droite, cond
}

// afficher dessine l'écran de choix et traite la souris ; renvoie vrai
// quand le joueur part au pas de tir.
func (e *ecranMenu) afficher(t texte) (lancer bool) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	gauche, droite, cond := e.disposer(w, h)
	souris := rl.GetMousePosition()
	clic := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	if e.page == PageChapitres {
		rl.ClearBackground(fondMenu)
		e.fondGarde(t, w, h)
		e.onglets(t, souris, clic)
		if e.page == PageChapitres { // le clic a pu changer de page
			return e.pageChapitres(t, souris, clic)
		}
		return false
	}

	// Une liste ouverte capte la souris.
	ouverte := (*liste)(nil)
	for _, l := range []*liste{&e.stand, &e.calibres, &e.mun, &e.lun} {
		if l.ouverte {
			ouverte = l
		}
	}
	if ouverte != nil {
		z := ouverte.zoneOuverte()
		if wh := rl.GetMouseWheelMove(); wh != 0 {
			ouverte.premier = max(0, min(len(ouverte.elements)-visibles, ouverte.premier-int(wh)))
		}
		if clic {
			if rl.CheckCollisionPointRec(souris, z) {
				i := ouverte.premier + int((souris.Y-z.Y)/ouverte.rect.Height)
				if i >= 0 && i < len(ouverte.elements) {
					ouverte.choisi = i
					if ouverte == &e.calibres {
						e.majMunitions("")
					}
					if ouverte == &e.stand {
						// Chaque stand a sa météo, que le joueur peut ensuite régler.
						e.conditions = jeu.Stands[i].Conditions()
					}
					e.defil = [2]float32{}
				}
			}
			ouverte.ouverte = false
			clic = false
		}
	} else {
		// La molette fait défiler le panneau survolé.
		if wh := rl.GetMouseWheelMove(); wh != 0 {
			for k, r := range []rl.Rectangle{gauche, droite} {
				if rl.CheckCollisionPointRec(souris, r) {
					e.defil[k] = float32(math.Max(0, math.Min(float64(e.contenu[k]-r.Height+20), float64(e.defil[k]-wh*40))))
				}
			}
		}
	}
	if ouverte == nil && clic {
		for _, l := range []*liste{&e.stand, &e.calibres, &e.mun, &e.lun} {
			if rl.CheckCollisionPointRec(souris, l.rect) {
				l.ouverte = true
				l.premier = max(0, min(len(l.elements)-visibles, l.choisi-visibles/2))
			}
		}
		if rl.CheckCollisionPointRec(souris, e.bouton) {
			lancer = true
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) && ouverte == nil {
		lancer = true
	}

	rl.ClearBackground(fondMenu)
	if ouverte == nil {
		e.onglets(t, souris, clic)
	} else {
		e.onglets(t, souris, false)
	}
	t.paragraphe(jeu.Stands[e.stand.choisi].Description+" La molette fait défiler les fiches.",
		34, 58, e.lun.rect.X-34-24, 14, rl.Fade(papier, 0.75))

	e.contenu[0] = e.panneauCalibre(t, gauche, e.defil[0])
	e.contenu[1] = e.panneauLunette(t, droite, e.defil[1])

	e.bandeConditions(t, cond, ouverte == nil)
	t.ecrire("Entrée : au pas de tir · Tab : chapitres · Échap : quitter · au stand, Échap revient ici", 32, h-42, 16, rl.Fade(papier, 0.5))
	if e.erreur != "" {
		t.ecrire(e.erreur, 32, h-20, 16, rl.NewColor(240, 120, 100, 255))
	}

	survol := rl.CheckCollisionPointRec(souris, e.bouton) && ouverte == nil
	c := accent
	if survol {
		c = rl.NewColor(196, 82, 52, 255)
	}
	rl.DrawRectangleRounded(e.bouton, 0.2, 8, c)
	lb := "Au pas de tir  →"
	t.ecrire(lb, e.bouton.X+(e.bouton.Width-t.largeur(lb, 22))/2, e.bouton.Y+11, 22, papier)

	// Les listes, puis la liste ouverte par-dessus tout le reste.
	for _, l := range []*liste{&e.stand, &e.calibres, &e.mun, &e.lun} {
		e.dessinerListe(t, l, souris)
	}
	if ouverte != nil && ouverte.ouverte {
		e.dessinerOuverte(t, ouverte, souris)
	}
	return lancer
}

func (e *ecranMenu) dessinerListe(t texte, l *liste, souris rl.Vector2) {
	t.encre(l.titre, l.rect.X, l.rect.Y-20, 14, rl.Fade(papier, 0.65))
	fond := papier
	if rl.CheckCollisionPointRec(souris, l.rect) {
		fond = rl.NewColor(246, 241, 228, 255)
	}
	rl.DrawRectangleRounded(l.rect, 0.15, 6, fond)
	t.encre(coupe(t, l.elements[l.choisi], l.rect.Width-40, 18), l.rect.X+12, l.rect.Y+8, 18, encre)
	// Flèche.
	x, y := l.rect.X+l.rect.Width-22, l.rect.Y+l.rect.Height/2
	rl.DrawTriangle(rl.NewVector2(x-6, y-3), rl.NewVector2(x, y+4), rl.NewVector2(x+6, y-3), encreDouce)
}

func (e *ecranMenu) dessinerOuverte(t texte, l *liste, souris rl.Vector2) {
	z := l.zoneOuverte()
	rl.DrawRectangleRec(rl.NewRectangle(z.X+4, z.Y+6, z.Width, z.Height), rl.Fade(rl.Black, 0.35))
	rl.DrawRectangleRec(z, papier)
	for k := 0; k < min(visibles, len(l.elements)); k++ {
		i := l.premier + k
		r := rl.NewRectangle(z.X, z.Y+float32(k)*l.rect.Height, z.Width, l.rect.Height)
		switch {
		case i == l.choisi:
			rl.DrawRectangleRec(r, rl.NewColor(214, 200, 170, 255))
		case rl.CheckCollisionPointRec(souris, r):
			rl.DrawRectangleRec(r, rl.NewColor(226, 216, 194, 255))
		}
		t.encre(coupe(t, l.elements[i], z.Width-24, 18), r.X+12, r.Y+8, 18, encre)
	}
	if len(l.elements) > visibles {
		// Ascenseur.
		f := float32(l.premier) / float32(len(l.elements)-visibles)
		hb := z.Height * float32(visibles) / float32(len(l.elements))
		rl.DrawRectangleRec(rl.NewRectangle(z.X+z.Width-6, z.Y+f*(z.Height-hb), 4, hb), encreDouce)
	}
	rl.DrawRectangleLinesEx(z, 1, encreDouce)
}

// panneauCalibre : la cartouche à l'échelle, la munition, la description et l'histoire.
// Renvoie la hauteur du contenu.
func (e *ecranMenu) panneauCalibre(t texte, r rl.Rectangle, defil float32) float32 {
	c, m := e.calibre(), e.munition()
	rl.DrawRectangleRounded(r, 0.03, 8, papier)
	rl.BeginScissorMode(int32(r.X), int32(r.Y), int32(r.Width), int32(r.Height))
	defer rl.EndScissorMode()
	x, y, larg := r.X+20, r.Y+16-defil, r.Width-40
	haut := y

	t.encre(c.Nom, x, y, 24, encre)
	y += 32
	t.encre(fmt.Sprintf("Origine %s · balle %s mm · zéro %.0f m · portée en jeu %.0f m", c.Origine, mm(c.DiametreMM), c.ZeroM, c.PorteeM), x, y, 15, encreDouce)
	y += 26
	y = dessinerCartouche(t, c, x, y, larg) + 10
	e0 := 0.5 * m.MasseG / 1000 * m.VitesseMS * m.VitesseMS
	t.encre(fmt.Sprintf("%s : %s g · %.0f m/s · BC %s · %.0f J", m.Nom, mm(m.MasseG), m.VitesseMS, virgule("%.3f", m.BCG1), e0), x, y, 16, encre)
	y += 22
	y = t.paragraphe(m.Note, x, y, larg, 15, encreDouce) + 10
	y = t.paragraphe(c.Description, x, y, larg, 15, encre) + 8
	y = t.paragraphe("Histoire. "+c.Histoire, x, y, larg, 15, encre) + 8
	return t.paragraphe("Dans le jeu. "+c.EnJeu, x, y, larg, 15, encreDouce) - haut
}

// panneauLunette : l'aperçu du réticule, les caractéristiques et l'histoire.
// Renvoie la hauteur du contenu.
func (e *ecranMenu) panneauLunette(t texte, r rl.Rectangle, defil float32) float32 {
	l := e.lunette()
	rl.DrawRectangleRounded(r, 0.03, 8, papier)
	rl.BeginScissorMode(int32(r.X), int32(r.Y), int32(r.Width), int32(r.Height))
	defer rl.EndScissorMode()
	x, y, larg := r.X+20, r.Y+16-defil, r.Width-40
	haut := y

	nom := l.Nom
	if l.Inventee {
		nom += " (inventée)"
	}
	t.encre(nom, x, y, 24, encre)
	y += 32
	gross := virgule("%g×", l.GrossMin)
	if l.GrossMax > l.GrossMin {
		gross = strings.ReplaceAll(fmt.Sprintf("%g-%g×, %s plan focal", l.GrossMin, l.GrossMax, l.PlanFocal), ".", ",")
	}
	hausse := "tourelles"
	if l.Hausse.Type == optiques.Tambour {
		hausse = fmt.Sprintf("tambour de %g à %g m", l.Hausse.PasM, l.Hausse.PasM*float64(l.Hausse.Reperes))
	}
	t.encre(fmt.Sprintf("%s · %d · %s · %s", l.Origine, l.Annee, gross, hausse), x, y, 15, encreDouce)
	y += 26

	// Aperçu du réticule, au grossissement maximal, à gauche du texte.
	rayonApercu := float32(math.Min(110, float64(larg)*0.24))
	cx, cy := x+rayonApercu, y+rayonApercu
	e.apercuReticule(l, cx, cy, rayonApercu, r)
	tx := x + 2*rayonApercu + 20
	ty := t.paragraphe(l.Reticule.Description, tx, y+4, larg-(tx-x), 15, encre)
	y = float32(math.Max(float64(ty), float64(y+2*rayonApercu))) + 14

	y = t.paragraphe(l.Description, x, y, larg, 15, encre) + 8
	y = t.paragraphe("Histoire. "+l.Histoire, x, y, larg, 15, encre) + 8
	return t.paragraphe("Dans le jeu. "+l.EnJeu, x, y, larg, 15, encreDouce) - haut
}

// apercuReticule dessine le réticule dans un cercle, découpé par le panneau r.
func (e *ecranMenu) apercuReticule(l *optiques.Lunette, cx, cy, rayon float32, panneau rl.Rectangle) {
	ch, ok := e.chevrons[l.ID]
	if !ok && l.Hausse.Type == optiques.Tambour {
		ch, _ = l.Hausse.ViseesAuDela(e.m.Munitions, 3)
		e.chevrons[l.ID] = ch
	}
	champ := l.ChampDeg * math.Pi / 180 * 1000 * l.GrossMin / l.GrossMax
	px := rayon / float32(champ/2)
	rl.DrawCircleV(rl.NewVector2(cx, cy), rayon, rl.NewColor(227, 232, 226, 255))
	// Le réticule ne doit pas sortir du cercle : on le découpe au carré qui
	// l'entoure, puis un anneau couleur papier masque les coins.
	rl.EndScissorMode()
	rl.BeginScissorMode(int32(cx-rayon), int32(cy-rayon), int32(2*rayon)+1, int32(2*rayon)+1)
	dessinerReticule(l, ch, cx, cy, px, 3)
	rl.DrawRing(rl.NewVector2(cx, cy), rayon, rayon*1.5, 0, 360, 96, papier)
	rl.EndScissorMode()
	rl.BeginScissorMode(int32(panneau.X), int32(panneau.Y), int32(panneau.Width), int32(panneau.Height))
	rl.DrawRing(rl.NewVector2(cx, cy), rayon, rayon+3, 0, 360, 96, encre)
}

// dessinerCartouche dessine le profil d'une cartouche à l'échelle commune de
// toutes les cartouches (la plus longue remplit la largeur) ; renvoie le bas du dessin.
func dessinerCartouche(t texte, c *munitions.Calibre, x, y, larg float32) float32 {
	etui, balle, err := illustrations.ProfilCartouche(c)
	if err != nil {
		t.encre(err.Error(), x, y, 15, accent)
		return y + 20
	}
	s := larg / 155 // pixels par mm : 155 mm couvre la 12,7×108 (147,5 mm)
	axe := y + 12*s
	cuivre, bordCuivre := rl.NewColor(184, 115, 58, 255), rl.NewColor(110, 63, 23, 255)
	if c.ID == "22lr" {
		cuivre, bordCuivre = rl.NewColor(141, 145, 150, 255), rl.NewColor(74, 77, 82, 255)
	}
	profil(balle, x, axe, s, cuivre, bordCuivre)
	profil(etui, x, axe, s, rl.NewColor(209, 169, 79, 255), rl.NewColor(122, 90, 23, 255))
	// Cote de la longueur et échelle de 1 cm.
	bas := axe + 12*s
	fin := x + float32(c.LongueurMM)*s
	rl.DrawLineEx(rl.NewVector2(x, bas), rl.NewVector2(fin, bas), 1, encreDouce)
	rl.DrawLineEx(rl.NewVector2(x, bas-4), rl.NewVector2(x, bas+4), 1, encreDouce)
	rl.DrawLineEx(rl.NewVector2(fin, bas-4), rl.NewVector2(fin, bas+4), 1, encreDouce)
	t.encre(fmt.Sprintf("%s mm · étui %s mm · culot %s mm (%s)", mm(c.LongueurMM), mm(c.EtuiMM), mm(c.CulotMM), c.TypeCulot), x, bas+6, 14, encreDouce)
	ex := x + larg - 10*s
	rl.DrawLineEx(rl.NewVector2(ex, axe-10*s), rl.NewVector2(ex+10*s, axe-10*s), 2, encre)
	t.encre("1 cm", ex, axe-10*s-20, 14, encreDouce)
	return bas + 26
}

// profil remplit un profil symétrique, tranche par tranche, et trace son contour.
func profil(p []illustrations.Point, x, axe, s float32, fond, bord rl.Color) {
	pt := func(q illustrations.Point, signe float32) rl.Vector2 {
		return rl.NewVector2(x+float32(q.X)*s, axe-signe*float32(q.R)*s)
	}
	for i := 0; i+1 < len(p); i++ {
		a, b, c, d := pt(p[i], 1), pt(p[i+1], 1), pt(p[i+1], -1), pt(p[i], -1)
		for _, tri := range [][3]rl.Vector2{{a, d, c}, {a, c, b}} {
			rl.DrawTriangle(tri[0], tri[1], tri[2], fond)
			rl.DrawTriangle(tri[0], tri[2], tri[1], fond) // l'autre sens de parcours
		}
	}
	for _, signe := range []float32{1, -1} {
		for i := 0; i+1 < len(p); i++ {
			rl.DrawLineEx(pt(p[i], signe), pt(p[i+1], signe), 1.2, bord)
		}
	}
	rl.DrawLineEx(pt(p[0], 1), pt(p[0], -1), 1.2, bord)
	rl.DrawLineEx(pt(p[len(p)-1], 1), pt(p[len(p)-1], -1), 1.2, bord)
}

// encre écrit sans ombre, pour les panneaux clairs.
func (t texte) encre(s string, x, y, taille float32, c rl.Color) {
	rl.DrawTextEx(t.police, s, rl.NewVector2(x, y), taille, 1, c)
}

// paragraphe écrit un texte coupé à la largeur donnée ; renvoie le bas du texte.
func (t texte) paragraphe(s string, x, y, larg, taille float32, c rl.Color) float32 {
	ligne := ""
	for _, mot := range strings.Fields(s) {
		essai := mot
		if ligne != "" {
			essai = ligne + " " + mot
		}
		if t.largeur(essai, taille) > larg && ligne != "" {
			t.encre(ligne, x, y, taille, c)
			y += taille * 1.35
			ligne = mot
		} else {
			ligne = essai
		}
	}
	if ligne != "" {
		t.encre(ligne, x, y, taille, c)
		y += taille * 1.35
	}
	return y
}

// coupe raccourcit un texte trop long avec des points de suspension.
func coupe(t texte, s string, larg, taille float32) string {
	if t.largeur(s, taille) <= larg {
		return s
	}
	r := []rune(s)
	for len(r) > 1 && t.largeur(string(r)+"…", taille) > larg {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// mm écrit une mesure à la française, sans zéros inutiles.
func mm(v float64) string {
	return strings.ReplaceAll(strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), "."), ".", ",")
}
