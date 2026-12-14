// Package rendu affiche une partie en 3D avec raylib et transmet les
// commandes du joueur. C'est le seul package (avec cmd/volkov) qui dépend
// de raylib : tout le reste se teste sans écran.
//
// Le repère du monde du moteur (X nord, Y haut, Z est) est direct, comme celui
// de raylib : les coordonnées passent telles quelles.
package rendu

import (
	"fmt"
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/carnet"
	"github.com/laurentpoirierfr/sniper/internal/jeu"
)

const (
	champNormal   = 55.0 // champ de vision vertical sans lunette, en degrés
	attenteImpact = 1.4  // secondes passées à regarder l'impact
)

// etat : ce que le rendu ajoute à la partie (vue, options, effets).
type etat struct {
	p       *jeu.Partie
	decor   decor
	ralenti float64 // vitesse du temps pendant le suivi de la balle
	lunette bool
	// jumelles : on regarde aux jumelles (J, ou le clic droit au prologue).
	jumelles      bool
	grossissement float64
	cameraBalle   bool
	suivie        bool    // la caméra suit la balle en vol
	finSuivi      float64 // instant où la caméra revient au tireur
	camSuivi      rl.Camera3D
	aideVent      bool
	aide          bool
	dernier       string
	dernierT      float64
	effets        effets
	sons          *sons
	air           air
	voute         voute
	averse        *averse
	balle         *rl.Model // la balle du calibre, en vraie grandeur
	mirage        *mirage
	herbes        []touffe
	bouffees      []bouffee
	alea          *rand.Rand
	carnet        *carnet.Carnet // le carnet qui se garde d'une partie à l'autre
	mission       suiviMission
	carnetOuvert  bool
	modeles       *lesModeles
	coupT         float64       // instant du dernier coup, pour le recul
	foret         [][]rl.Matrix // cèdres, par variante
	rochers       [][]rl.Matrix
	immeubles     [][]rl.Matrix // par type et teinte
	tour          [][]rl.Matrix // la tour du tireur
	plantes       []lotPlantes
	objets        map[string][][]rl.Matrix
	page          int
	saisie        string  // note en cours d'écriture
	distTir       float64 // distance de la cible visée au dernier tir
	orbite        orbite  // position de la caméra qui suit la balle, à la souris
	dirVol        vec     // direction du vol, pour orienter l'orbite après l'impact
	centreImpact  vec
	police        texte
}

// Options de lancement.
type Options struct {
	// Capture : si non vide, le jeu tire sur la cible visée, enregistre une
	// image dans ce fichier PNG peu après l'impact, puis se ferme. Sert à
	// vérifier le rendu sans jouer. Avec un menu, c'est l'écran de choix
	// qui est enregistré.
	Capture     string
	Lunette     bool // commencer dans la lunette
	CameraBalle bool
	// CaptureVol : avec Capture, l'image est prise pendant le vol de la
	// balle, aux deux tiers de la distance, au lieu d'après l'impact.
	CaptureVol bool
	// Carnet : le carnet de tir qui se garde ; nil, rien n'est noté.
	Carnet *carnet.Carnet
	// PageCarnet : si positive, le carnet est ouvert à cette page (1 = la première).
	PageCarnet int
	// Wayland : garder la fenêtre Wayland native, sans icône, plutôt que
	// passer par XWayland.
	Wayland bool
	// Recommencer : refait la partie, pour rejouer une mission.
	Recommencer func() (*jeu.Partie, error)
	// Jumelles : la partie commence aux jumelles.
	Jumelles bool
	// Grossissement de départ, pour une lunette à grossissement variable (0 = minimal).
	Grossissement float64
}

// decor : les terrains d'un lieu, construits une seule fois.
type decor struct{ vallee, fond terrain }

// Lancer ouvre la fenêtre. Avec un menu, le joueur choisit son arme avant
// chaque partie et Échap ramène au choix ; sinon la partie p commence tout
// de suite et Échap quitte.
func Lancer(p *jeu.Partie, m *Menu, o Options) {
	titre := "Le Carnet de Volkov"
	if p != nil {
		titre += " — " + p.Lieu
	}
	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagWindowResizable | rl.FlagVsyncHint)
	if !o.Wayland {
		preferX11()
	}
	rl.InitWindow(1280, 720, titre)
	defer rl.CloseWindow()
	poserIcone()
	rl.SetTargetFPS(120)
	rl.SetExitKey(rl.KeyNull) // Échap est géré par le jeu

	police, son := chargerPolice(), chargerSons()
	defer son.fermer()
	brouillard := chargerAir()
	defer brouillard.fermer()
	mir := chargerMirage()
	defer mir.fermer()
	vout := chargerVoute()
	defer vout.fermer()
	decors := map[string]decor{}
	mods := nouveauxModeles(brouillard)
	defer mods.fermer()
	balles := map[string]*rl.Model{}

	var menu *ecranMenu
	if m != nil {
		menu = nouvelEcranMenu(m, o.Carnet)
		defer menu.fermer()
	}
	var e *etat
	demarrer := func(p *jeu.Partie) {
		cle := fmt.Sprintf("%s/%v", p.Lieu, p.Conditions.Neige)
		d, ok := decors[cle]
		if !ok {
			rayon := p.Relief.Pas * float64(p.Relief.NX-1) / 2
			bas, _ := p.Relief.Etendue()
			fond := couleurMontagnes
			if p.Conditions.Neige {
				fond = couleurMontagnesNeige
			}
			d = decor{nouveauTerrain(p.Relief, avecRoute(p, couleurSol(p.Paysage, p.Conditions.Neige)), 4), nouveauTerrain(montagnes(rayon, bas), fond, 4)}
			d.vallee.modele.Materials.Shader = brouillard.shader
			d.fond.modele.Materials.Shader = brouillard.shader
			decors[cle] = d
		}
		g := math.Max(p.Lunette.GrossMin, math.Min(p.Lunette.GrossMax, o.Grossissement))
		imm, tour := placerImmeubles(p.Blocs, p.Tour)
		e = &etat{p: p, decor: d, grossissement: g, aideVent: true, aide: true, orbite: orbiteDefaut,
			sons: son, police: police, lunette: o.Lunette, cameraBalle: o.CameraBalle,
			air: brouillard, voute: vout, averse: nouvelleAverse(p.Conditions.Pluie),
			modeles: mods, mirage: mir, herbes: semerHerbes(p), alea: rand.New(rand.NewPCG(5, 6)),
			coupT: -10, foret: placerCedres(p.Arbres), rochers: placerRochers(p.Rochers), immeubles: imm, tour: tour, plantes: placerPlantes(p), objets: placerObjets(p), carnet: o.Carnet, mission: nouveauSuivi(), carnetOuvert: o.PageCarnet > 0, page: max(0, o.PageCarnet-1)}
		brouillard.regler(p.Conditions)
		son.preparerCoup(p.TirSonore(), p.Echos())
		if p.Jumelles {
			// Au prologue, pas de lunette : le clic droit lève les jumelles.
			e.jumelles, e.lunette = o.Lunette, false
		}
		if o.Jumelles {
			e.jumelles, e.lunette = true, false
		}
		if o.Capture != "" && p.Mission != nil {
			e.mission.briefing = len(p.Mission.Briefing) // le jeu tire seul
		}
		b, ok := balles[p.Calibre.ID]
		if !ok {
			if m, ok := modeleBalle(p.Calibre); ok {
				m.Materials.Shader = brouillard.shader
				b = &m
			}
			balles[p.Calibre.ID] = b
		}
		e.balle = b
		rl.SetWindowTitle("Le Carnet de Volkov — " + p.Lieu)
		rl.DisableCursor()
	}
	if p != nil {
		demarrer(p)
	}

	refaire := o.Recommencer
	images, capture := 0, -1
	for !rl.WindowShouldClose() {
		images++
		if e == nil {
			// Écran de choix.
			son.ambiance(0)
			rl.BeginDrawing()
			lancer := menu.afficher(police)
			rl.EndDrawing()
			if o.Capture != "" && images == 10 {
				rl.TakeScreenshot(o.Capture)
				break
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				break
			}
			if lancer {
				choix := menu.choix()
				if o.Carnet != nil {
					choix.Fins = o.Carnet.Fins()
				}
				np, err := m.Fabrique(choix)
				if err != nil {
					menu.erreur = err.Error()
					continue
				}
				menu.erreur = ""
				refaire = func() (*jeu.Partie, error) { return m.Fabrique(choix) }
				demarrer(np)
			}
			continue
		}

		dt := math.Min(float64(rl.GetFrameTime()), 0.05)
		if o.Capture != "" {
			dt = 1.0 / 60 // temps régulier, indépendant de la machine
			// Une mission où l'on ne tire pas se capture sans tirer.
			silence := e.p.Mission != nil && e.p.Mission.Silence != "" || e.jumelles
			if images == 30 && !silence {
				e.tirer()
			}
			if silence && capture < 0 {
				capture = 90
			}
			if b := e.p.Balle; o.CaptureVol && capture < 0 && b != nil && b.Pos.Sub(e.p.Oeil).Norme() > e.distTir*2/3 {
				capture = images
			}
			if capture < 0 && len(e.p.Carnet) > 0 {
				capture = images + 20
			}
			if images == capture {
				rl.TakeScreenshot(o.Capture)
				break
			}
		} else {
			if rl.IsKeyPressed(rl.KeyEscape) && e.carnetOuvert {
				e.carnetOuvert = false
				e.image(dt)
				continue
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				if menu == nil {
					break
				}
				e = nil
				menu.chapitre = menu.premierAJouer() // une mission a pu ouvrir le chapitre suivant
				rl.EnableCursor()
				rl.SetWindowTitle("Le Carnet de Volkov")
				continue
			}
			e.commandes()
			if e.mission.relancer && refaire != nil {
				if np, err := refaire(); err == nil {
					demarrer(np)
					continue
				}
				e.mission.relancer = false
			}
		}
		e.image(dt)
	}
}

// image fait avancer la partie de dt et la dessine.
func (e *etat) image(dt float64) {
	p := e.p
	ralenti := 1.0
	if e.suivie && p.Balle != nil {
		ralenti = e.ralenti
	}
	if imp, ok := p.Avancer(dt, ralenti); ok {
		e.impact(imp)
	}
	p.Observer(dt*ralenti, (e.lunette || e.jumelles) && !e.suivie && e.finSuivi == 0)
	if imp, ok := p.Riposte(); ok {
		// La balle de l'autre, dans le sac, à un mètre : le coup sourd du
		// sable, et rien d'autre ; on n'entend jamais tirer l'Écho.
		e.effets.impact(p, imp)
		e.sons.jouer(e.sons.terre, 0.9)
	}
	e.suivreMission()
	if !e.suivie && e.finSuivi > 0 && p.Temps >= e.finSuivi {
		e.finSuivi = 0
	}
	e.sons.avancer(p.Temps)
	pl := p.Conditions.Pluie
	ambiance := []float32{0, 0.25, 0.45, 0.7}[max(0, min(int(pl), 3))]
	if p.Conditions.NeigeQuiTombe() {
		ambiance *= 0.25 // la neige tombe sans bruit : il ne reste que le vent
	}
	e.sons.ambiance(ambiance)

	e.bouffees = souffler(p, e.bouffees, e.alea, dt*ralenti)

	cam := e.camera()
	vueTireur := !e.suivie && e.finSuivi == 0
	ampl := float32(0)
	if vueTireur {
		ampl = e.amplitudeMirage()
	}
	if ampl > 0 {
		// Dans la lunette, par temps chaud : la scène passe par le mirage.
		rl.BeginTextureMode(e.mirage.image())
		e.scene(cam)
		rl.EndTextureMode()
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		// Le vent de travers fait défiler les ondes (+ = vers la droite).
		e.mirage.afficher(float32(p.Temps), ampl, 3*penteMirage(p, cam)*7)
	} else {
		rl.BeginDrawing()
		e.scene(cam)
	}
	e.averse.dessiner(pl, p.Conditions.NeigeQuiTombe(), dt*ralenti, penteVent(p, cam), vueTireur && e.lunette)
	e.interface2D(cam)
	rl.EndDrawing()
}

// scene dessine le ciel et le monde vus par la caméra.
func (e *etat) scene(cam rl.Camera3D) {
	p := e.p
	cielHaut, horizon := ciel(p.Conditions)
	rl.ClearBackground(horizon)
	if !e.voute.ok || p.Conditions.Nuit {
		rl.DrawRectangleGradientV(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), cielHaut, horizon)
	}
	rl.BeginMode3D(cam)
	e.voute.dessiner(cam, p.Conditions)
	e.air.eclairer(p)
	rl.BeginShaderMode(e.air.shader)
	e.decor.fond.dessiner()
	e.decor.vallee.dessiner()
	neige := p.Conditions.Neige
	e.modeles.regarder(cam)
	cedres := e.modeles.dessinerLot("cedre", e.foret, neige)
	e.modeles.dessinerLot("rocher", e.rochers, neige)
	for _, l := range e.plantes {
		e.modeles.dessinerLot(l.prefixe, l.places, neige)
	}
	immeubles := e.modeles.dessinerLot("immeuble", e.immeubles, neige) && e.modeles.dessinerLot("tour", e.tour, neige)
	for _, m := range modelesObjets {
		if places, ok := e.objets[m]; ok {
			e.modeles.dessinerLot(m, places, false)
		}
	}
	dessinerDecor(p, !cedres, !immeubles)
	dessinerTable(p, e.modeles.poste)
	if !p.Jumelles && !e.jumelles && (!e.lunette || !(!e.suivie && e.finSuivi == 0)) {
		// À l'œil nu, le fusil est à l'épaule ; dans la lunette, on ne voit
		// que ce qu'elle montre.
		dessinerFusil(e.modeles.fusil(p.Lunette.ID), p.Pointage(), math.Max(0, 1-(p.Temps-e.coupT)/0.25))
	}
	e.air.percer(p.Conditions.Pluie, 0.5)
	dessinerCibles(p, &e.effets)
	e.air.percer(p.Conditions.Pluie, 1)
	dessinerDrapeaux(p)
	dessinerHerbes(p, e.herbes)
	dessinerPoussieres(p, &e.effets)
	dessinerFumees(p)
	dessinerLumieres(p)
	dessinerReflets(p, cam)
	dessinerBouffees(p, e.bouffees)
	dessinerBalle(p, e.balle, e.suivie || e.finSuivi > 0, p.Temps-e.dernierT)
	rl.EndShaderMode()
	rl.EndMode3D()
}

// tirer lâche le coup. Avec la caméra qui suit la balle, le ralenti est
// choisi pour que le vol dure environ trois secondes, quelle que soit la distance.
func (e *etat) tirer() {
	p := e.p
	dist := 300.0
	if i := p.CibleVisee(); i >= 0 {
		dist = p.Cibles[i].Distance
	}
	if !p.Tirer() {
		return
	}
	e.distTir = dist
	e.coupT = p.Temps
	e.sons.tirer()
	if e.cameraBalle {
		vol := dist / (0.75 * p.Munition.VitesseMS) // durée de vol approchée
		e.ralenti = math.Max(0.03, math.Min(1, vol/3))
		e.suivie = true
	}
}

func (e *etat) commandes() {
	p := e.p
	if rl.IsKeyPressed(rl.KeyTab) {
		e.carnetOuvert = !e.carnetOuvert
	}
	if e.carnetOuvert {
		e.commandesCarnet()
		p.RetenirSouffle(false)
		return
	}
	if e.commandesMission() {
		p.RetenirSouffle(false)
		return
	}
	regarde := !e.suivie && e.finSuivi == 0
	if regarde {
		d := rl.GetMouseDelta()
		sens := 0.07 * e.champ() / champNormal
		p.AzimutDeg += float64(d.X) * sens
		p.SiteDeg = math.Max(-60, math.Min(60, p.SiteDeg-float64(d.Y)*sens))
	} else {
		e.commandesOrbite()
	}
	switch {
	case !regarde:
	case rl.IsMouseButtonPressed(rl.MouseButtonRight) && p.Jumelles:
		e.jumelles = !e.jumelles
	case rl.IsMouseButtonPressed(rl.MouseButtonRight):
		// Des jumelles, le clic droit passe à la lunette.
		e.lunette, e.jumelles = !e.lunette || e.jumelles, false
	case rl.IsKeyPressed(rl.KeyJ) && !p.Jumelles:
		// Les jumelles, pour chercher et mesurer ; on ne tire pas avec.
		e.jumelles = !e.jumelles
		e.lunette = false
	}
	if w := rl.GetMouseWheelMove(); w != 0 && e.lunette && regarde {
		l := p.Lunette
		e.grossissement = math.Max(l.GrossMin, math.Min(l.GrossMax, e.grossissement*math.Pow(1.15, float64(w))))
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && regarde && !e.jumelles {
		e.tirer()
	}
	touche := func(k int32) bool { return rl.IsKeyPressed(k) || rl.IsKeyPressedRepeat(k) }
	hausse, derive, mise := p.PositionTambour, p.ClicsDerive, p.MiseAuPoint
	switch {
	case touche(rl.KeyUp):
		p.TournerHausse(1)
	case touche(rl.KeyDown):
		p.TournerHausse(-1)
	case touche(rl.KeyRight):
		p.TournerDerive(1)
	case touche(rl.KeyLeft):
		p.TournerDerive(-1)
	case touche(rl.KeyPageUp):
		p.TournerParallaxe(1)
	case touche(rl.KeyPageDown):
		p.TournerParallaxe(-1)
	}
	// Chaque cran s'entend : clic sec des tourelles, cran plus sourd du
	// tambour et de la molette de parallaxe.
	switch {
	case p.ClicsDerive != derive || p.PositionTambour != hausse && p.Tambour == nil:
		e.sons.jouer(e.sons.clic, 0.5)
	case p.PositionTambour != hausse || p.MiseAuPoint != mise:
		e.sons.jouer(e.sons.cran, 0.5)
	}
	if rl.IsKeyPressed(rl.KeyL) {
		if p.Eclairage == 5 {
			p.RegleEclairage(-5)
		} else {
			p.RegleEclairage(1)
		}
	}
	p.RetenirSouffle(rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift))
	if rl.IsKeyPressed(rl.KeyC) {
		e.cameraBalle = !e.cameraBalle
	}
	if rl.IsKeyPressed(rl.KeyN) {
		p.Nettoyer() // l'écouvillon : le canon redevient propre
	}
	// Régler la lunette comme conseillé, ou corriger d'après le dernier tir.
	if regarde && (rl.IsKeyPressed(rl.KeyR) || rl.IsKeyPressed(rl.KeyT)) {
		if c, ok := p.Conseiller(); ok {
			switch {
			case rl.IsKeyPressed(rl.KeyR):
				p.Appliquer(c.Reglage)
			case c.Correction != nil:
				p.Appliquer(*c.Correction)
			}
		}
	}
	if rl.IsKeyPressed(rl.KeyV) {
		e.aideVent = !e.aideVent
	}
	if rl.IsKeyPressed(rl.KeyH) {
		e.aide = !e.aide
	}
	if rl.IsKeyPressed(rl.KeyF11) {
		rl.ToggleFullscreen()
	}
}

// impact : effets, sons (qui reviennent à la vitesse du son) et compte rendu.
func (e *etat) impact(imp jeu.Impact) {
	p := e.p
	e.effets.impact(p, imp)
	retard := imp.Distance / p.Atmo.VitesseSon()
	// La pluie couvre les bruits lointains.
	couvert := float32(1 - 0.18*float64(p.Conditions.Pluie))
	switch {
	case imp.Cible >= 0 && !p.Cibles[imp.Cible].Materiel():
		e.sons.plusTard(p.Temps+retard, e.sons.gong, 0.9*couvert)
	case imp.Objet >= 0 && p.Objets[imp.Objet].Modele != "homme":
		e.sons.plusTard(p.Temps+retard, e.sons.gong, 0.45*couvert) // de la tôle
	default:
		e.sons.plusTard(p.Temps+retard, e.sons.terre, 0.5*couvert)
	}
	if n := len(p.Carnet); n > 0 {
		e.dernier, e.dernierT = p.Carnet[n-1].Resume(), p.Temps
		e.noterTir()
	}
	if e.suivie {
		e.suivie, e.finSuivi = false, p.Temps+attenteImpact
		e.centreImpact = imp.Pos // la caméra recule et tourne autour de l'impact
	}
}

// champ renvoie le champ de vision vertical courant, en degrés.
func (e *etat) champ() float64 {
	if e.jumelles {
		return champJumelles
	}
	if e.lunette {
		l := e.p.Lunette
		return l.ChampDeg * l.GrossMin / e.grossissement
	}
	return champNormal
}

func (e *etat) camera() rl.Camera3D {
	p := e.p
	if e.suivie && p.Balle != nil {
		// Autour du milieu de la balle, à quelques centimètres.
		e.dirVol = p.Balle.Vel.Mul(1 / p.Balle.Vel.Norme())
		e.camSuivi = e.auDessusDuSol(e.orbite.camera(p.Balle.Pos.Add(e.dirVol.Mul(0.015)), e.dirVol, reculBalle))
		return e.camSuivi
	}
	if e.finSuivi > 0 {
		// On regarde l'impact encore un instant, de plus loin.
		e.camSuivi = e.auDessusDuSol(e.orbite.camera(e.centreImpact, e.dirVol, reculImpact))
		return e.camSuivi
	}
	pt := p.Pointage()
	// Aux jumelles, à main levée, le tremblement se voit, sans parallaxe.
	if !e.lunette && !e.jumelles {
		// Sans lunette, le tremblement ne se voit presque pas.
		pt = balistique.Pointage{Oeil: p.Oeil, AzimutDeg: p.AzimutDeg, SiteDeg: p.SiteDeg}
	} else if e.lunette {
		// Parallaxe : l'image glisse sous le réticule, qui reste l'axe du tir.
		d, h := p.ErreurParallaxe()
		pt.AzimutDeg -= d / 1000 * 180 / math.Pi
		pt.SiteDeg -= h / 1000 * 180 / math.Pi
	}
	return rl.Camera3D{
		Position: v3(pt.Oeil), Target: v3(pt.Oeil.Add(pt.Visee())), Up: v3(haut),
		Fovy: float32(e.champ()), Projection: rl.CameraPerspective,
	}
}

func (e *etat) interface2D(cam rl.Camera3D) {
	p := e.p
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	t := e.police
	blanc := rl.NewColor(235, 232, 220, 255)
	vueTireur := !e.suivie && e.finSuivi == 0

	if vueTireur && e.jumelles {
		px := float32(float64(h/2) / math.Tan(float64(cam.Fovy)/2*math.Pi/180) / 1000)
		dessinerJumelles(t, w, h, px)
	} else if vueTireur && e.lunette {
		// Pixels par mrad : la moitié de la hauteur de l'écran couvre la moitié du champ.
		px := float32(float64(h/2) / math.Tan(float64(cam.Fovy)/2*math.Pi/180) / 1000)
		dessinerReticule(p.Lunette, p.ChevronsAuDela, w/2, h/2, px, p.Eclairage)
		ombreOeil(p.Excentrage())
		masqueLunette() // après le réticule, qui ne doit pas déborder du champ
		if p.Lunette.GrossMax > p.Lunette.GrossMin {
			g := virgule("%.1f×", e.grossissement)
			t.ecrire(g, w/2+h*0.36, h*0.06, 22, blanc)
		}
	} else if vueTireur {
		rl.DrawCircleV(rl.NewVector2(w/2, h/2), 2, rl.Fade(rl.White, 0.8))
	}
	if !vueTireur {
		t.ecrire("Caméra qui suit la balle", w/2-t.largeur("Caméra qui suit la balle", 20)/2, h*0.16+50, 20, blanc)
		aide := "Souris : tourner autour · molette : recul · R : vue par défaut · clic gauche : revenir au tireur"
		t.ecrire(aide, w/2-t.largeur(aide, 16)/2, h-36, 16, rl.Fade(blanc, 0.8))
	}

	cond := fmt.Sprintf("Altitude %s m · %.0f °C · %.0f %% · air %s kg/m³",
		milliers(p.Atmo.AltitudeM), p.Atmo.TempC, p.Atmo.HumiditePct, virgule("%.2f", p.Atmo.Densite()))
	if pl := p.Conditions.Pluie; pl > jeu.SansPluie {
		nom := pl.String()
		if p.Conditions.NeigeQuiTombe() {
			nom = "neige qui tombe"
		}
		cond += fmt.Sprintf(" · %s, visibilité %s m", nom, milliers(pl.VisibiliteM()))
	}
	t.panneau(20, 16, []string{p.Lieu, cond}, 18)
	if !vueTireur {
		// Pendant le suivi, seulement la balle et le paysage.
		if e.dernier != "" && p.Temps-e.dernierT < 6 {
			l := t.largeur(e.dernier, 24)
			t.panneau(w/2-l/2, h*0.16, []string{e.dernier}, 24)
		}
		return
	}
	infos := reglages(p)
	if e.jumelles {
		infos = []string{"Jumelles 8×30 · échelle en millièmes", "Un millième : un mètre vu à mille mètres"}
	}
	if e.aideVent {
		infos = append(infos, lignesVent(p))
		if i := p.CibleVisee(); i >= 0 {
			infos = append(infos, "Visée : "+p.Cibles[i].Nom)
			infos = append(infos, lignesConseil(p)...)
		}
	}
	if e.cameraBalle {
		infos = append(infos, "Caméra balle : oui (C)")
	}
	t.panneau(20, h-float32(len(infos))*23-50, infos, 18)
	t.jaugeSouffle(p, 20, h-34)

	if e.dernier != "" && p.Temps-e.dernierT < 6 {
		l := t.largeur(e.dernier, 24)
		t.panneau(w/2-l/2, h*0.16, []string{e.dernier}, 24)
	}
	if e.aide {
		lignes := commandes(e.jumelles || p.Jumelles, p.Jumelles)
		l := float32(0)
		for _, s := range lignes {
			l = max(l, t.largeur(s, 16))
		}
		t.panneau(w-l-30, h-float32(len(lignes))*21-20, lignes, 16)
	}
	e.dessinerMission(w, h)
	if e.carnetOuvert {
		e.dessinerCarnet()
	}
}
