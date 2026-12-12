package rendu

import (
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// Le déroulement d'une mission à l'écran : le briefing, réplique par
// réplique, avant le premier coup ; les objectifs en haut à droite ; ce
// que disent les personnages, en sous-titre ; et l'écran de fin.

// suiviMission : ce que l'écran garde de la mission.
type suiviMission struct {
	briefing    int // réplique du briefing affichée
	replique    jeu.Replique
	repliqueFin float64 // jusqu'à quand le sous-titre reste
	finT        float64 // quand la mission s'est terminée (−1 : en cours)
	notee       bool    // la fin est notée dans le carnet
	relancer    bool    // le joueur demande à recommencer
}

func nouveauSuivi() suiviMission { return suiviMission{finT: -1} }

// enBriefing : le briefing n'est pas fini.
func (e *etat) enBriefing() bool {
	m := e.p.Mission
	return m != nil && e.mission.briefing < len(m.Briefing)
}

// ecranFin : la mission est finie et tout a été dit ; l'écran de fin
// s'affiche une seconde après.
func (e *etat) ecranFin() bool {
	m := e.p.Mission
	return m != nil && m.Etat != jeu.EnCours && e.mission.finT >= 0 && e.p.Temps > e.mission.finT+1 &&
		e.p.Temps > e.mission.repliqueFin && m.EnAttente() == 0 && e.p.Balle == nil
}

// suivreMission fait avancer les sous-titres et note la fin.
func (e *etat) suivreMission() {
	m, p := e.p.Mission, e.p
	if m == nil {
		return
	}
	if p.Temps > e.mission.repliqueFin {
		if r, ok := m.Repliquer(); ok {
			e.mission.replique = r
			e.mission.repliqueFin = p.Temps + 2.5 + float64(len([]rune(r.Texte)))/18
		} else {
			e.mission.replique = jeu.Replique{}
		}
	}
	if m.Etat != jeu.EnCours && e.mission.finT < 0 {
		e.mission.finT = p.Temps
	}
	if m.Etat != jeu.EnCours && !e.mission.notee && e.carnet != nil {
		e.mission.notee = true
		_ = e.carnet.Terminer(m.ID, m.Etat == jeu.Reussie, m.Coups, time.Now())
		if m.Fin != "" {
			_ = e.carnet.NoterFin(m.ID, m.Fin)
		}
	}
}

// resumeMission : une ligne pour le carnet et l'écran de fin.
func resumeMission(m *jeu.Mission) string {
	faits := 0
	for _, o := range m.Objectifs {
		if o.Fait {
			faits++
		}
	}
	cartouches := fmt.Sprintf("%d cartouche%s", m.Coups, pluriel(m.Coups))
	switch {
	case m.Fin == jeu.FinBaisse:
		return fmt.Sprintf("« %s » : réussie, le fusil baissé, après %s.", m.Titre, cartouches)
	case m.Etat == jeu.Reussie && m.Coups == 0:
		return fmt.Sprintf("« %s » : réussie.", m.Titre)
	case m.Etat == jeu.Reussie:
		return fmt.Sprintf("« %s » : réussie en %s.", m.Titre, cartouches)
	}
	return fmt.Sprintf("« %s » : échouée (%s), %d objectif%s sur %d, %s.",
		m.Titre, m.Raison, faits, pluriel(faits), len(m.Objectifs), cartouches)
}

func pluriel(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}

// commandesMission traite le clavier pendant le briefing et à l'écran de
// fin ; elle renvoie vrai si elle a pris la main.
func (e *etat) commandesMission() bool {
	suite := rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) || rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	switch {
	case e.enBriefing():
		if suite {
			e.mission.briefing++
		}
		return true
	case e.ecranFin():
		if rl.IsKeyPressed(rl.KeyEnter) {
			e.mission.relancer = true
		}
		return true
	case (e.lunette || e.jumelles) && e.p.EstimationVisee() >= 0 && (rl.IsKeyPressed(rl.KeyOne) || rl.IsKeyPressed(rl.KeyTwo) || rl.IsKeyPressed(rl.KeyThree)):
		// Choisir une distance, la jumelle sur l'objet.
		i := 0
		switch {
		case rl.IsKeyPressed(rl.KeyTwo):
			i = 1
		case rl.IsKeyPressed(rl.KeyThree):
			i = 2
		}
		e.p.Mission.Estimer(e.p.EstimationVisee(), i)
		return false
	case e.p.Mission != nil && e.p.Mission.ChoixOuvert() && rl.IsKeyPressed(rl.KeyB):
		// Baisser le fusil : on quitte la lunette, et l'on ne tire plus.
		e.p.Mission.Baisser()
		e.lunette, e.jumelles = false, false
		return true
	}
	return false
}

// dessinerMission : objectifs, sous-titre, briefing et écran de fin.
func (e *etat) dessinerMission(w, h float32) {
	m := e.p.Mission
	if m == nil {
		return
	}
	t := e.police
	blanc := rl.NewColor(235, 232, 220, 255)
	ambre := rl.NewColor(236, 186, 92, 255)
	vert := rl.NewColor(150, 210, 140, 255)

	// Les objectifs, en haut à droite.
	lignes := []string{m.Titre}
	for _, o := range m.Objectifs {
		marque := "○ "
		if o.Fait {
			marque = "✓ "
		}
		lignes = append(lignes, marque+o.Texte)
	}
	if r := m.Restantes(); r >= 0 {
		lignes = append(lignes, fmt.Sprintf("Cartouches : %d", r))
	}
	if m.ChoixOuvert() {
		lignes = append(lignes, "B : baisser le fusil")
	}
	if k := e.p.EstimationVisee(); k >= 0 && (e.lunette || e.jumelles) {
		c := m.Objectifs[k].Estime.Choix
		lignes = append(lignes, fmt.Sprintf("Distance ? 1 : %.0f m · 2 : %.0f m · 3 : %.0f m", c[0], c[1], c[2]))
	}
	larg := float32(0)
	for _, l := range lignes {
		larg = max(larg, t.largeur(l, 18))
	}
	x, y := w-larg-30, float32(100)
	rl.DrawRectangleRounded(rl.NewRectangle(x-12, y-10, larg+24, float32(len(lignes))*24+14), 0.08, 6, rl.Fade(rl.Black, 0.5))
	for i, l := range lignes {
		c := blanc
		switch {
		case i == 0:
			c = ambre
		case i <= len(m.Objectifs) && m.Objectifs[i-1].Fait:
			c = vert
		}
		t.ecrire(l, x, y+float32(i)*24, 18, c)
	}

	// Le sous-titre : qui parle, et ce qu'il dit ; en haut, sous le compte
	// rendu du tir, pour ne cacher ni la visée ni les réglages.
	if r := e.mission.replique; r.Texte != "" && !e.enBriefing() {
		e.boiteReplique(r, w/2, h*0.16+52, min(w*0.5, 720), "")
	}

	if e.enBriefing() {
		rl.DrawRectangle(0, 0, int32(w), int32(h), rl.Fade(rl.Black, 0.35))
		t.ecrire(m.Titre, w/2-t.largeur(m.Titre, 34)/2, h*0.28, 34, ambre)
		suite := fmt.Sprintf("Entrée : suite (%d/%d)", e.mission.briefing+1, len(m.Briefing))
		e.boiteReplique(m.Briefing[e.mission.briefing], w/2, h*0.42, min(w*0.6, 820), suite)
	}

	if e.ecranFin() {
		rl.DrawRectangle(0, 0, int32(w), int32(h), rl.Fade(rl.Black, 0.45))
		titre, c := "Mission réussie", vert
		if m.Etat == jeu.Echouee {
			titre, c = "Mission échouée", rl.NewColor(230, 120, 100, 255)
		}
		t.ecrire(titre, w/2-t.largeur(titre, 40)/2, h*0.34, 40, c)
		res := resumeMission(m)
		lb := min(w*0.6, 820)
		t.paragraphe(res, w/2-lb/2, h*0.34+64, lb, 22, blanc)
		aide := "Entrée : recommencer · Tab : carnet · Échap : quitter"
		t.ecrire(aide, w/2-t.largeur(aide, 18)/2, h*0.34+150, 18, rl.Fade(blanc, 0.8))
	}
}

// boiteReplique dessine une réplique dans une boîte centrée en (cx, y),
// le nom de celui qui parle au-dessus, et une ligne d'aide en dessous.
func (e *etat) boiteReplique(r jeu.Replique, cx, y, larg float32, aide string) {
	t := e.police
	// Hauteur du paragraphe : on le mesure en l'écrivant hors de l'écran.
	haut := t.paragraphe(r.Texte, -10000, 0, larg-40, 22, rl.Blank)
	hb := 40 + haut + 10
	if aide != "" {
		hb += 28
	}
	x := cx - larg/2
	rl.DrawRectangleRounded(rl.NewRectangle(x, y, larg, hb), 0.06, 8, rl.Fade(rl.Black, 0.6))
	t.ecrire(r.Qui, x+20, y+10, 20, rl.NewColor(236, 186, 92, 255))
	t.paragraphe(r.Texte, x+20, y+40, larg-40, 22, rl.NewColor(235, 232, 220, 255))
	if aide != "" {
		t.ecrire(aide, x+larg-20-t.largeur(aide, 16), y+hb-26, 16, rl.Fade(rl.NewColor(235, 232, 220, 255), 0.7))
	}
}
