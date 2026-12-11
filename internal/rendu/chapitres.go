package rendu

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// La page des chapitres de l'écran de choix : l'histoire, chapitre par
// chapitre, avec ce que le carnet en garde. Un chapitre s'ouvre quand le
// précédent est réussi.

// Pages de l'écran de choix.
const (
	PageChapitres = iota
	PageExercice
)

// reussie dit si le carnet garde la mission comme réussie.
func (e *ecranMenu) reussie(mission string) bool {
	return e.carnet != nil && e.carnet.Reussie(mission)
}

// premierAJouer : le premier chapitre ouvert qui n'est pas encore
// réussi, ou le dernier ouvert.
func (e *ecranMenu) premierAJouer() int {
	dernier := 0
	for i, c := range jeu.Chapitres {
		if !jeu.Ouvert(i, e.reussie) {
			continue
		}
		dernier = i
		if !e.reussie(c.Mission) {
			return i
		}
	}
	return dernier
}

// etatChapitre : ce qu'on dit du chapitre i, et s'il se joue.
func (e *ecranMenu) etatChapitre(i int) (string, bool) {
	c := jeu.Chapitres[i]
	switch {
	case c.Mission == "":
		return "À venir", false
	case !jeu.Ouvert(i, e.reussie):
		return fmt.Sprintf("Fermé : réussis d'abord le chapitre %d", i), false
	}
	if e.carnet == nil {
		return "Pas encore joué", true
	}
	r, ok := e.carnet.Missions[c.Mission]
	switch {
	case !ok:
		return "Pas encore joué", true
	case r.Reussie:
		return fmt.Sprintf("Réussi en %d cartouche%s · %d essai%s", r.Coups, pluriel(r.Coups), r.Essais, pluriel(r.Essais)), true
	default:
		return fmt.Sprintf("Pas encore réussi · %d essai%s", r.Essais, pluriel(r.Essais)), true
	}
}

// fermer libère l'image de garde.
func (e *ecranMenu) fermer() {
	if e.gardeOK {
		rl.UnloadTexture(e.garde)
	}
}

// Le fusil de l'image de garde, de la crosse à la bouche, en pixels de
// l'image : la page le garde entier à droite des chapitres.
const gardeCrosse, gardeBouche = 135, 790

// largeurChapitres : la colonne des chapitres, à gauche.
func largeurChapitres(w float32) float32 { return min(560, w*0.44) }

// fondGarde dessine l'image de garde à droite, à pleine hauteur, la
// bouche du fusil près du bord ; à gauche, elle se fond dans le fond.
func (e *ecranMenu) fondGarde(t texte, w, h float32) {
	if !e.gardeOK {
		return
	}
	iw, ih := float32(e.garde.Width), float32(e.garde.Height)
	ech := h / ih
	// Si la place manque, l'image rétrécit pour garder le fusil entier.
	libre := w - 16 - (32 + largeurChapitres(w))
	ech = min(ech, libre/(gardeBouche-gardeCrosse))
	x := w - 16 - gardeBouche*ech
	y := h - ih*ech
	rl.DrawTexturePro(e.garde, rl.NewRectangle(0, 0, iw, ih),
		rl.NewRectangle(x, y, iw*ech, ih*ech), rl.Vector2{}, 0, rl.White)
	// Le bord gauche de l'image se fond dans le fond, et le haut aussi
	// quand l'image ne couvre pas toute la hauteur.
	fondu := min(260, iw*ech/3)
	rl.DrawRectangleGradientH(int32(x), 0, int32(fondu), int32(h), fondMenu, rl.Fade(fondMenu, 0))
	if y > 0 {
		rl.DrawRectangleGradientV(0, int32(y), int32(w), 80, fondMenu, rl.Fade(fondMenu, 0))
	}
	rl.DrawRectangleGradientH(0, 0, int32(32+largeurChapitres(w)+40), int32(h), rl.Fade(fondMenu, 0.75), rl.Fade(fondMenu, 0))
	titre := "Le Carnet de Volkov"
	t.ecrire(titre, w-32-t.largeur(titre, 46), 26, 46, papier)
}

// onglets dessine les deux onglets en haut et change de page au clic ou
// à la touche Tab.
func (e *ecranMenu) onglets(t texte, souris rl.Vector2, clic bool) {
	noms := []string{"Chapitres", "Stand d'exercice"}
	x := float32(32)
	for i, n := range noms {
		l := t.largeur(n, 28)
		r := rl.NewRectangle(x-4, 10, l+8, 40)
		if clic && rl.CheckCollisionPointRec(souris, r) {
			e.page = i
		}
		c := rl.Fade(papier, 0.45)
		if i == e.page {
			c = papier
			rl.DrawRectangle(int32(x), 46, int32(l), 3, accent)
		} else if rl.CheckCollisionPointRec(souris, r) {
			c = rl.Fade(papier, 0.75)
		}
		t.ecrire(n, x, 14, 28, c)
		x += l + 40
	}
	if rl.IsKeyPressed(rl.KeyTab) {
		e.page = 1 - e.page
	}
}

// pageChapitres dessine la liste des chapitres ; renvoie vrai quand le
// joueur lance le chapitre choisi.
func (e *ecranMenu) pageChapitres(t texte, souris rl.Vector2, clic bool) (lancer bool) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	marge := float32(32)
	larg := w - 2*marge
	if e.gardeOK {
		larg = largeurChapitres(w) // le fusil reste visible à droite
	}
	n := len(jeu.Chapitres)
	haut := min(96, (h-70-100)/float32(n))
	y0 := float32(70)
	if rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyUp) {
		pas := 1
		if rl.IsKeyPressed(rl.KeyUp) {
			pas = -1
		}
		for k := e.chapitre + pas; k >= 0 && k < n; k += pas {
			if _, ok := e.etatChapitre(k); ok {
				e.chapitre = k
				break
			}
		}
	}

	for i, c := range jeu.Chapitres {
		r := rl.NewRectangle(marge, y0+float32(i)*haut, larg, haut-10)
		etat, ouvert := e.etatChapitre(i)
		survol := ouvert && rl.CheckCollisionPointRec(souris, r)
		if survol && clic {
			if e.chapitre == i {
				lancer = true // second clic : on y va
			}
			e.chapitre = i
		}
		fond := rl.Fade(fondMenu, 0.78)
		switch {
		case i == e.chapitre:
			fond = papier
		case survol:
			fond = rl.Fade(fondMenu, 0.95)
		}
		rl.DrawRectangleRounded(r, 0.12, 8, fond)
		texteC, douce := papier, rl.Fade(papier, 0.65)
		if !ouvert {
			texteC, douce = rl.Fade(papier, 0.4), rl.Fade(papier, 0.3)
		}
		if i == e.chapitre {
			texteC, douce = encre, encreDouce
		}
		taille := min(22, (haut-10)*0.22)
		titre := fmt.Sprintf("%d · %s", c.Numero, c.Titre)
		t.encre(titre, r.X+18, r.Y+10, taille, texteC)
		t.encre(c.Arme, r.X+18+t.largeur(titre, taille)+18, r.Y+10+taille*0.2, taille*0.75, douce)
		t.encre(coupe(t, c.Resume, r.Width-36, taille*0.72), r.X+18, r.Y+8+taille*1.45, taille*0.72, douce)
		ce := douce
		if ouvert && e.reussie(c.Mission) {
			ce = rl.NewColor(80, 140, 70, 255)
			if i != e.chapitre {
				ce = rl.NewColor(150, 210, 140, 255)
			}
		}
		t.encre(etat, r.X+18, r.Y+8+taille*2.6, taille*0.72, ce)
	}

	// Le bouton.
	e.bouton = rl.NewRectangle(w-marge-260, h-72, 260, 46)
	if clic && rl.CheckCollisionPointRec(souris, e.bouton) {
		lancer = true
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		lancer = true
	}
	c := accent
	if rl.CheckCollisionPointRec(souris, e.bouton) {
		c = rl.NewColor(196, 82, 52, 255)
	}
	rl.DrawRectangleRounded(e.bouton, 0.2, 8, c)
	lb := fmt.Sprintf("Chapitre %d  →", jeu.Chapitres[e.chapitre].Numero)
	t.ecrire(lb, e.bouton.X+(e.bouton.Width-t.largeur(lb, 22))/2, e.bouton.Y+11, 22, papier)
	t.ecrire("Entrée ou double clic : jouer · ↑ ↓ : choisir · Tab : stand d'exercice · Échap : quitter", 32, h-42, 16, rl.Fade(papier, 0.5))
	if e.erreur != "" {
		t.ecrire(e.erreur, 32, h-20, 16, rl.NewColor(240, 120, 100, 255))
	}
	return lancer
}
