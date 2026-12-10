package rendu

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/carnet"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

// Pages du carnet : la partie en cours, les données de tir de l'arme, les
// notes du joueur, puis les pages de Grigori.
const (
	pagePartie = iota
	pageDonnees
	pageNotes
	pageGrigori // première page de Grigori
)

func nombrePages() int { return pageGrigori + len(carnet.Grigori) }

// noterTir recopie le dernier tir de la partie dans le carnet qui se garde.
func (e *etat) noterTir() {
	p := e.p
	if e.carnet == nil || len(p.Carnet) == 0 {
		return
	}
	en := p.Carnet[len(p.Carnet)-1]
	elev := p.Hausse.Mrad(int(en.Tambour))
	if p.Tambour != nil {
		elev = p.Tambour.Elevation(en.Tambour)
	}
	angle := 0.0
	for _, c := range p.Cibles {
		if c.Nom == en.Cible {
			angle = balistique.PointageVers(p.Oeil, c.Plaque.Centre).SiteDeg
		}
	}
	t := carnet.Tir{
		Date: time.Now(), Stand: p.Lieu,
		Calibre: p.Calibre.ID, Munition: p.Munition.ID, Lunette: p.Lunette.ID,
		Cible: en.Cible, Distance: en.Distance, AngleDeg: angle,
		AltitudeM: p.Atmo.AltitudeM, TempC: p.Atmo.TempC, VentMS: en.VentMS, VentHeure: en.VentHeure,
		Hausse: en.Tambour, HausseMrad: elev, ClicsDerive: en.ClicsDerive, DeriveMrad: p.Derive.Mrad(en.ClicsDerive),
		Touche: en.Touche, Ecart: en.Ecart, EcartDroite: en.EcartDroite, EcartHaut: en.EcartHaut,
	}
	if err := e.carnet.Noter(t); err != nil {
		e.dernier, e.dernierT = "Carnet non enregistré : "+err.Error(), p.Temps
	}
}

// commandesCarnet : le carnet ouvert prend le clavier. ← → tournent les
// pages ; sur la page des notes, on écrit, Entrée garde la note.
func (e *etat) commandesCarnet() {
	touche := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	n := nombrePages()
	switch {
	case touche(rl.KeyRight) || touche(rl.KeyPageDown):
		e.page = (e.page + 1) % n
	case touche(rl.KeyLeft) || touche(rl.KeyPageUp):
		e.page = (e.page + n - 1) % n
	}
	if e.page != pageNotes {
		return
	}
	for c := rl.GetCharPressed(); c > 0; c = rl.GetCharPressed() {
		if utf8.RuneCountInString(e.saisie) < 160 {
			e.saisie += string(c)
		}
	}
	if touche(rl.KeyBackspace) && e.saisie != "" {
		_, taille := utf8.DecodeLastRuneInString(e.saisie)
		e.saisie = e.saisie[:len(e.saisie)-taille]
	}
	if rl.IsKeyPressed(rl.KeyEnter) && strings.TrimSpace(e.saisie) != "" && e.carnet != nil {
		if err := e.carnet.Annoter(strings.TrimSpace(e.saisie), time.Now()); err != nil {
			e.dernier, e.dernierT = "Note non enregistrée : "+err.Error(), e.p.Temps
		}
		e.saisie = ""
	}
}

// dessinerCarnet : une page de papier au milieu de l'écran.
func (e *etat) dessinerCarnet() {
	t := e.police
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	pw, ph := min(w*0.72, 900), h*0.84
	r := rl.NewRectangle((w-pw)/2, (h-ph)/2, pw, ph)
	rl.DrawRectangle(0, 0, int32(w), int32(h), rl.Fade(rl.Black, 0.45))
	rl.DrawRectangleRounded(r, 0.02, 8, papier)
	// Lignes du papier et marge rouge.
	for y := r.Y + 90; y < r.Y+r.Height-50; y += 26 {
		rl.DrawLineV(rl.NewVector2(r.X+20, y), rl.NewVector2(r.X+r.Width-20, y), rl.Fade(rl.NewColor(120, 150, 190, 255), 0.25))
	}
	rl.DrawLineV(rl.NewVector2(r.X+60, r.Y+20), rl.NewVector2(r.X+60, r.Y+r.Height-20), rl.Fade(accent, 0.4))

	x, y, larg := r.X+76, r.Y+28, r.Width-110
	titre, lignes := e.contenuPage()
	t.encre(titre, x, y, 26, encre)
	y += 52
	for _, l := range lignes {
		if y > r.Y+r.Height-70 {
			t.encre("…", x, y, 17, encreDouce)
			break
		}
		if strings.HasPrefix(l, "§") { // paragraphe
			y = t.paragraphe(l[len("§"):], x, y, larg, 17, encre) + 10 // renvoie le bas du paragraphe
			continue
		}
		t.encre(l, x, y, 17, encreDouce)
		y += 26
	}
	pied := fmt.Sprintf("← %d / %d →   ·   Tab ou Échap : refermer", e.page+1, nombrePages())
	if e.page == pageNotes {
		pied = "Écris, puis Entrée pour garder la note   ·   " + pied
	}
	t.encre(pied, r.X+r.Width-t.largeur(pied, 15)-24, r.Y+r.Height-36, 15, encreDouce)
}

// contenuPage renvoie le titre et les lignes de la page ouverte ; une ligne
// qui commence par § est un paragraphe à couper.
func (e *etat) contenuPage() (string, []string) {
	p := e.p
	switch e.page {
	case pagePartie:
		l := []string{}
		debut := max(0, len(p.Carnet)-16)
		for i, en := range p.Carnet[debut:] {
			l = append(l, fmt.Sprintf("%2d. %s · vent %s m/s de %s h · hausse %s · dérive %+d",
				debut+i+1, en.Resume(), virgule("%.1f", en.VentMS), virgule("%.1f", en.VentHeure), virgule("%.2f", en.Tambour), en.ClicsDerive))
		}
		if len(l) == 0 {
			l = append(l, "Aucun tir pour l'instant.")
		}
		return "Cette partie — " + p.Lieu, l
	case pageDonnees:
		arme := p.Calibre.ID + "/" + p.Munition.ID + "/" + p.Lunette.ID
		l := []string{fmt.Sprintf("%s · %s · %s", p.Calibre.Nom, p.Munition.Nom, p.Lunette.Nom), ""}
		var d []carnet.Donnee
		if e.carnet != nil {
			d = e.carnet.Donnees(arme)
		}
		if len(d) == 0 {
			l = append(l, "Pas encore de tir noté avec cette arme.")
		}
		for _, x := range d {
			h := "pas encore touché"
			if x.Touches > 0 {
				h = "hausse " + virgule("%.1f", x.HausseMrad) + " mrad" + reglageEn(p, x.HausseMrad)
			}
			l = append(l, fmt.Sprintf("%5.0f m   %s   (%d touchés sur %d)", x.Distance, h, x.Touches, x.Tirs))
		}
		l = append(l, "", "§Hausses moyennes des tirs qui ont touché, toutes parties confondues, ramenées à plat (en pente, multiplie par le cosinus de l'angle).")
		return "Données de tir", l
	case pageNotes:
		l := []string{}
		if e.carnet != nil {
			notes := e.carnet.Notes
			for _, n := range notes[max(0, len(notes)-12):] {
				l = append(l, "§"+n.Date.Format("02/01/2006")+" — "+n.Texte)
			}
		}
		curseur := ""
		if int(rl.GetTime()*2)%2 == 0 {
			curseur = "_"
		}
		l = append(l, "§> "+e.saisie+curseur)
		return "Mes notes", l
	default:
		g := carnet.Grigori[e.page-pageGrigori]
		l := []string{}
		for _, para := range g.Texte {
			l = append(l, "§"+para)
		}
		return "Grigori — " + g.Titre, l
	}
}

// reglageEn traduit une hausse en mrad dans l'unité de la lunette.
func reglageEn(p *jeu.Partie, mrad float64) string {
	if p.Tambour != nil {
		best, pos := 1e9, 0.0
		for x := 0.0; x <= float64(len(p.Tambour.Elev)-1)+1e-9; x += 0.25 {
			if d := abs64(p.Tambour.Elevation(x) - mrad); d < best {
				best, pos = d, x
			}
		}
		return ", repère " + virgule("%.2f", pos)
	}
	return ", " + clics(p.Hausse.Clics(mrad))
}

func abs64(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
