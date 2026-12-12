package jeu

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
	"github.com/laurentpoirierfr/sniper/internal/monde"
	"github.com/laurentpoirierfr/sniper/internal/munitions"
	"github.com/laurentpoirierfr/sniper/internal/optiques"
)

// OptionsStand règle le stand ; la valeur zéro donne le stand normal.
type OptionsStand struct {
	// Stand : identifiant du stand (voir Stands) ; vide pour la vallée.
	Stand                      string
	SansVent                   bool // air calme (pour les tests et l'apprentissage)
	SansTremblement            bool
	Calibre, Munition, Lunette string // vides : l'arme par défaut du stand
	// Conditions : météo et altitude ; nil pour celles du stand.
	Conditions *Conditions
	// Mission : identifiant d'une mission de Missions ; vide pour tirer librement.
	Mission string
	// Fins : les fins choisies aux missions à choix déjà réussies, par
	// mission (voir Mission.Fin) : les chapitres suivants s'en souviennent.
	Fins map[string]string
}

// Paysages : ce qui couvre le sol, pour le rendu.
const (
	Aride = "aride"
	Foret = "foret"
	Ville = "ville"
)

// plan d'un stand : relief, poste de tir, cibles et drapeaux.
type plan struct {
	lieu      string
	vallee    monde.Vallee
	table     float64 // abscisse (X) du poste de tir, sur l'axe de la vallée
	aplanir   float64 // rayon de la plate-forme aplanie autour du poste (0 : 6 m)
	cibles    []planCible
	drapeaux  []float64 // distances des drapeaux
	decalDrap float64   // décalage latéral des drapeaux
	// hauteurTour : le tireur est sur le toit d'une tour de cette hauteur.
	hauteurTour float64
	// sansTable : le tireur s'appuie sur le rebord ; une table devant l'œil
	// masquerait les tirs plongeants.
	sansTable  bool
	paysage    string // Aride, Foret ou Ville
	conditions Conditions
	defaut     [3]string // calibre, munition, lunette par défaut
	premiere   int       // cible visée au départ
	// toits : au stand de la tour, les distances des plaques posées sur les
	// toits des immeubles.
	toits []float64
	// peupler pose les objets et leurs cibles, une fois le relief fait.
	peupler func(p *Partie, tx float64)
	// jumelles : on y observe aux jumelles, sans tirer (Partie.Jumelles).
	jumelles bool
	// cerfsVolants : les drapeaux sont des cerfs-volants.
	cerfsVolants bool
	// tableMer : le conseil (R) donne la hausse de la table de Lina,
	// calculée au niveau de la mer et à plat.
	tableMer bool
	// zones : le vent par zones, de l'œil vers la cible : jusqu'à quelle
	// distance (le long de l'axe), et le vent ; le premier est celui du
	// poste, conditions.VentMS et VentHeure n'y servent pas. Le conseil
	// (R) ne connaît alors que le vent du poste.
	zones []zonePlan
}

// zonePlan : une zone de vent d'un stand.
type zonePlan struct {
	jusqua, vitesse, heure float64
}

// planCible : distance en ligne droite depuis l'œil, décalage latéral et rayon.
type planCible struct{ dist, decal, rayon float64 }

// Stand : un stand de tir à choisir.
type Stand struct {
	ID, Nom     string
	Description string
	plan        func() plan
}

// Stands : tous les stands, le premier par défaut.
var Stands = []Stand{
	{"vallee", "La vallée", "Une grande vallée à 2 200 m d'altitude, dix plaques de 100 à 1 000 m sur un fond presque plat.", planVallee},
	{"foret", "La forêt de cèdres", "Des couloirs de tir dans une forêt de cèdres de l'Hindou Kouch, dix plaques de 50 à 500 m. Les troncs arrêtent la balle.", planForet},
	{"montee", "Le versant : tir vers le haut", "Du fond de la vallée vers un versant qui se redresse : huit plaques de 100 à 800 m, de 12° à 30° au-dessus de l'horizon.", planMontee},
	{"descente", "La crête : tir vers le bas", "Du rebord d'une crête vers la vallée : huit plaques de 100 à 800 m, de 25° à 14° sous l'horizon.", planDescente},
	{"tour", "La tour", "Sur le toit d'une tour de vingt étages (60 m), en lisière de ville : huit plaques de 100 à 800 m entre les immeubles, qui arrêtent la balle.", planTour},
	{"grigori", "Le stand du vieil homme", "Le stand de Grigori : trois plaques à 50, 100 et 150 m au fond d'une vallée étroite.", planGrigori},
	{"lacets", "La route en lacets", "Du rebord d'une crête, au-dessus d'une route en lacets barrée par des fûts : un pick-up, une radio et un générateur, de 300 à 500 m, de 20° à 17° sous l'horizon.", planLacets},
	{"cirque", "Le cirque du col", "À 3 000 m, au fond d'un cirque enneigé : le relais des Hommes du Col sur la pente d'en face, de 500 à 700 m, de 23° à 28° au-dessus de l'horizon.", planCirque},
	{"camp", "Le camp, de nuit", "Une nuit sans lune, depuis une butte : un camp éclairé par deux projecteurs et un feu, de 170 à 250 m. À la VSS, la balle tombe de près de 2 m.", planCamp},
	{"versants", "Vallée contre vallée", "D'un versant à l'autre, par un après-midi chaud : trois cibles de 1 240 à 1 450 m, trois vents (notre versant, le fond, en face) et le mirage. Le conseil ne connaît que le vent du poste.", planVersants},
	{"col", "Le col", "À 3 400 m, sous la neige : d'une épaule du col à l'autre, près de 800 m au-dessus de l'ensellement. Trois vents, dont celui du couloir, fort et en rafales. Le conseil ne connaît que le vent du poste.", planCol},
	{"col-hiver", "Le col sous la neige", "Le col, le lendemain : la neige tombe, le vent est tombé. Dans l'ensellement, à 360 m, le convoi met les chaînes ; en face, à 780 m, l'autre épaule.", planColHiver},
	{"arrivee", "L'arrivée", "Une butte au-dessus de Darra-ye Sang, sans arme, aux jumelles : un camion à 420 m, un pick-up à 650 m, le village au-delà de 900 m, et les cerfs-volants des enfants.", planArrivee},
}

// Conditions renvoie la météo et l'altitude propres au stand.
func (s Stand) Conditions() Conditions { return s.plan().conditions }

// TrouverStand renvoie le stand d'identifiant id (vide : le premier).
func TrouverStand(id string) (*Stand, error) {
	if id == "" {
		return &Stands[0], nil
	}
	for i := range Stands {
		if Stands[i].ID == id {
			return &Stands[i], nil
		}
	}
	return nil, fmt.Errorf("stand %q inconnu", id)
}

// Ouvrir prépare la partie sur le stand choisi dans les options.
func Ouvrir(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	s, err := TrouverStand(o.Stand)
	if err != nil {
		return nil, err
	}
	pl := s.plan()
	pl.lieu = s.Nom
	return construire(pl, cat, lun, o)
}

// NouveauStand prépare le stand de Grigori (chapitre 1).
func NouveauStand(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	o.Stand = "grigori"
	return Ouvrir(cat, lun, o)
}

// NouvelExercice prépare le stand de la vallée.
func NouvelExercice(cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	o.Stand = "vallee"
	return Ouvrir(cat, lun, o)
}

// echelonnees : n plaques de pas en pas, de plus en plus grandes, tour à tour
// à gauche et à droite, de plus en plus écartées de l'axe (17 mrad pour la
// première, 5 mrad de plus à chaque plaque) : vue du tireur, aucune ne se
// cache derrière une plus proche.
func echelonnees(n int, pas float64) []planCible {
	var cibles []planCible
	for k := 1; k <= n; k++ {
		d := float64(k) * pas
		decal := (12 + 5*float64(k)) / 1000 * d
		if k%2 == 1 {
			decal = -decal
		}
		cibles = append(cibles, planCible{d, decal, 0.1 + 0.0004*d})
	}
	return cibles
}

// drapeauxJusqua : un drapeau tous les 100 m, à partir de 50 m.
func drapeauxJusqua(max float64) []float64 {
	var d []float64
	for x := 50.0; x <= max; x += 100 {
		d = append(d, x)
	}
	return d
}

// grandeVallee : la vallée des stands, dont les autres sont des variantes.
func grandeVallee(graine uint64) monde.Vallee {
	return monde.Vallee{Graine: graine, Points: 176, Pas: 8, PenteFond: 0.04, HauteurParoi: 320, DemiCouloir: 90}
}

var armeDefaut = [3]string{"762x54r", "7n1", "pso1"}

func planVallee() plan {
	return plan{
		vallee:     grandeVallee(2026),
		table:      -600,
		cibles:     echelonnees(10, 100),
		drapeaux:   drapeauxJusqua(1000),
		decalDrap:  32,
		conditions: ConditionsStand,
		defaut:     armeDefaut,
	}
}

func planForet() plan {
	v := grandeVallee(1919)
	v.HauteurParoi, v.DemiCouloir = 220, 160
	return plan{
		vallee:     v,
		table:      -300,
		cibles:     echelonnees(10, 50),
		drapeaux:   drapeauxJusqua(500),
		decalDrap:  -14,
		paysage:    Foret,
		conditions: Conditions{AltitudeM: 2400, TempC: 12, HumiditePct: 55, VentMS: 2, VentHeure: 4, Rafales: RafalesLegeres},
		defaut:     armeDefaut,
	}
}

// Le versant : l'altitude croît comme 0,149 s + 0,00061 s² à la distance s
// du poste. Le versant se redresse : chaque plaque est vue au-dessus de la
// précédente et le relief ne cache rien.
func planMontee() plan {
	const tx = -604 // sur un nœud de la grille
	v := grandeVallee(1838)
	v.PenteFond = 0
	v.Profil = func(x float64) float64 {
		s := x - tx
		if s <= 0 {
			return 0
		}
		return 0.149*s + 0.00061*s*s
	}
	return plan{
		vallee:     v,
		table:      tx,
		cibles:     echelonnees(8, 100),
		drapeaux:   drapeauxJusqua(800),
		decalDrap:  32,
		conditions: ConditionsStand,
		defaut:     armeDefaut,
	}
}

// La crête : le tireur est au rebord ; le terrain plonge puis s'adoucit,
// −250 (1 − e^(−s/500)) à la distance s. La plate-forme du poste est
// petite : une grande rognerait le rebord et cacherait les plaques proches.
func planDescente() plan {
	const tx = -604
	v := grandeVallee(1880)
	v.PenteFond = 0
	v.Profil = func(x float64) float64 {
		s := x - tx
		if s <= 0 {
			return 0
		}
		return -250 * (1 - math.Exp(-s/500))
	}
	return plan{
		vallee:     v,
		table:      tx,
		aplanir:    2,
		sansTable:  true,
		cibles:     echelonnees(8, 100),
		drapeaux:   drapeauxJusqua(800),
		decalDrap:  32,
		conditions: ConditionsStand,
		defaut:     armeDefaut,
	}
}

func planTour() plan {
	v := grandeVallee(1973)
	v.HauteurParoi, v.DemiCouloir, v.PenteFond = 140, 260, 0
	return plan{
		vallee:      v,
		table:       -600,
		aplanir:     16,
		cibles:      echelonnees(8, 100),
		drapeaux:    drapeauxJusqua(800),
		decalDrap:   32,
		hauteurTour: 60,
		toits:       []float64{150, 250, 350, 450, 550, 700},
		sansTable:   true,
		paysage:     Ville,
		conditions:  Conditions{AltitudeM: 1800, TempC: 24, HumiditePct: 30, VentMS: 5, VentHeure: 3, Rafales: RafalesMoyennes},
		defaut:      armeDefaut,
	}
}

func planGrigori() plan {
	return plan{
		vallee: monde.Vallee{
			Graine: 1986, Points: 129, Pas: 4,
			PenteFond: 0.04, HauteurParoi: 140, DemiCouloir: 35,
		},
		table:      -200,
		cibles:     []planCible{{50, -3, 0.10}, {100, 4, 0.15}, {150, -2, 0.20}},
		drapeaux:   []float64{25, 75, 125},
		decalDrap:  9,
		conditions: Conditions{AltitudeM: 2200, TempC: 18, HumiditePct: 25, VentMS: 3, VentHeure: 2.5, Rafales: RafalesMoyennes},
		defaut:     [3]string{"22lr", "std", "toz-grigori"},
	}
}

func construire(pl plan, cat *munitions.Catalogue, lun *optiques.Catalogue, o OptionsStand) (*Partie, error) {
	relief := pl.vallee.Generer()
	// Le poste de tir, au sud, sur une plate-forme aplanie.
	tx, tz := pl.table, 0.0
	rayon := pl.aplanir
	if rayon == 0 {
		rayon = 6
	}
	relief.Aplanir(tx, tz, rayon)

	cond := pl.conditions
	if o.Conditions != nil {
		cond = *o.Conditions
	}
	p := &Partie{
		Lieu:        pl.lieu,
		Paysage:     pl.paysage,
		Conditions:  cond,
		Atmo:        cond.Atmosphere(),
		Relief:      relief,
		Vent:        cond.vent(0), // la ligne de tir des stands suit le nord
		Oscillation: 0.5,
		souffle:     1,
		Tour:        -1,
		SansTable:   pl.sansTable,
		TableMer:    pl.tableMer,
		Fins:        o.Fins,
		Latitude:    LatitudeVallee,
		alea:        rand.New(rand.NewPCG(pl.vallee.Graine, 13)),
		Jumelles:    pl.jumelles,
	}
	if p.Paysage == "" {
		p.Paysage = Aride
	}
	for k, z := range pl.zones {
		c := cond
		c.VentMS, c.VentHeure = z.vitesse, z.heure
		v := c.vent(0)
		v.Phase = 37 * float64(k)
		p.Zones = append(p.Zones, ZoneVent{JusquA: tx + z.jusqua, Vent: v})
	}
	if len(p.Zones) > 0 {
		p.Vent, p.ConseilPoste = p.Zones[0].Vent, true
	}
	if o.SansVent {
		p.Vent, p.Zones = Vent{}, nil
	}
	if o.SansTremblement {
		p.Oscillation = 0
	}
	// Assis à la table : l'œil à 1,25 m au-dessus du sol, ou du toit.
	sol := relief.Hauteur(tx, tz)
	p.Oeil = balistique.Vec3{X: tx, Y: sol + pl.hauteurTour + 1.25, Z: tz}
	if pl.hauteurTour > 0 {
		// La tour : 20 m de côté, le tireur à 1,2 m du bord nord.
		p.Tour = len(p.Blocs)
		p.Blocs = append(p.Blocs, monde.Bloc{
			Min: balistique.Vec3{X: tx - 18.8, Y: sol - 2, Z: tz - 10},
			Max: balistique.Vec3{X: tx + 1.2, Y: sol + pl.hauteurTour, Z: tz + 10},
		})
	}

	for _, c := range pl.cibles {
		// La plaque est à c.dist de l'œil en ligne droite, dénivelé compris :
		// on cherche l'abscisse qui donne cette distance.
		z := tz + c.decal
		s := math.Sqrt(c.dist*c.dist - c.decal*c.decal)
		for range 60 {
			dh := relief.Hauteur(tx+s, z) + 1 - p.Oeil.Y
			s = 0.5*s + 0.5*math.Sqrt(math.Max(c.dist*c.dist-c.decal*c.decal-dh*dh, 1))
		}
		x := tx + s
		sol := relief.Hauteur(x, z)
		centre := balistique.Vec3{X: x, Y: sol + 1.0, Z: z}
		p.Cibles = append(p.Cibles, Cible{
			Nom:      fmt.Sprintf("Plaque de %.0f m", c.dist),
			Plaque:   monde.PlaqueFaceA(centre, p.Oeil, c.rayon),
			Pied:     balistique.Vec3{X: x, Y: sol, Z: z},
			Distance: centre.Sub(p.Oeil).Norme(),
			Objet:    -1,
		})
	}
	if pl.peupler != nil {
		pl.peupler(p, tx)
	}
	for _, d := range pl.drapeaux {
		x, z := tx+d, tz+pl.decalDrap
		h := 3.0
		if pl.cerfsVolants {
			h = 30
		}
		p.Drapeaux = append(p.Drapeaux, Drapeau{Pied: balistique.Vec3{X: x, Y: relief.Hauteur(x, z), Z: z}, Hauteur: h, CerfVolant: pl.cerfsVolants})
	}
	portee := 0.0
	for _, c := range p.Cibles {
		portee = math.Max(portee, c.Pied.X-tx)
	}
	switch p.Paysage {
	case Foret:
		p.planterForet(pl.vallee.Graine, portee, pl.vallee.DemiCouloir+60)
	case Ville:
		p.batirVille(pl.vallee.Graine, portee)
		p.poserSurLesToits(pl.toits)
	}
	switch p.Paysage {
	case Aride:
		p.semerRochers(pl.vallee.Graine, portee, pl.vallee.DemiCouloir+80, 600)
	case Foret:
		p.semerRochers(pl.vallee.Graine, portee, pl.vallee.DemiCouloir+60, 300)
	}
	p.semerPlantes(pl.vallee.Graine, portee, pl.vallee.DemiCouloir+60)

	cal, mun, l := o.Calibre, o.Munition, o.Lunette
	if cal == "" {
		cal, mun = pl.defaut[0], pl.defaut[1]
	}
	if l == "" {
		l = pl.defaut[2]
	}
	if err := p.Equiper(cat, lun, cal, mun, l); err != nil {
		return nil, err
	}
	// Le fusil pointe la première plaque ; sans plaque, le premier objet.
	switch {
	case len(p.Cibles) > 0:
		pt := balistique.PointageVers(p.Oeil, p.Cibles[pl.premiere].Plaque.Centre)
		p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	case len(p.Objets) > 0:
		pt := balistique.PointageVers(p.Oeil, p.Objets[0].Boite.Centre)
		p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
	}
	if o.Mission != "" {
		f, ok := Missions[o.Mission]
		if !ok {
			return nil, fmt.Errorf("mission %q inconnue", o.Mission)
		}
		p.Mission = f(p)
	}
	return p, nil
}

// degage renvoie la plus petite distance horizontale entre (x, z) et le
// poste de tir ou les lignes de visée vers les plaques et les drapeaux,
// prolongées de 8 m au-delà.
func (p *Partie) degage(x, z float64) float64 {
	d := math.Hypot(x-p.Oeil.X, z-p.Oeil.Z)
	vers := func(b balistique.Vec3) {
		ax, az := b.X-p.Oeil.X, b.Z-p.Oeil.Z
		l := math.Hypot(ax, az)
		ux, uz := ax/l, az/l
		t := math.Max(0, math.Min(l+8, (x-p.Oeil.X)*ux+(z-p.Oeil.Z)*uz))
		d = math.Min(d, math.Hypot(x-p.Oeil.X-t*ux, z-p.Oeil.Z-t*uz))
	}
	for _, c := range p.Cibles {
		vers(c.Plaque.Centre)
	}
	for _, f := range p.Drapeaux {
		vers(f.Pied)
	}
	// Les objets, et la route, restent dégagés eux aussi.
	for _, o := range p.Objets {
		g := Gabarits[o.Modele]
		d = math.Min(d, math.Hypot(x-o.Pied.X, z-o.Pied.Z)-math.Hypot(g.Long, g.Large)/2)
	}
	if len(p.Route) > 1 {
		d = math.Min(d, p.DistanceRoute(x, z)-4)
	}
	return d
}

// DistanceRoute renvoie la distance horizontale de (x, z) au milieu de la
// route (l'infini sans route).
func (p *Partie) DistanceRoute(x, z float64) float64 {
	d := math.Inf(1)
	for i := 1; i < len(p.Route); i++ {
		a, b := p.Route[i-1], p.Route[i]
		ux, uz := b.X-a.X, b.Z-a.Z
		l2 := ux*ux + uz*uz
		t := math.Max(0, math.Min(1, ((x-a.X)*ux+(z-a.Z)*uz)/l2))
		d = math.Min(d, math.Hypot(x-a.X-t*ux, z-a.Z-t*uz))
	}
	return d
}

// semerRochers sème des blocs de pierre dans la vallée, beaucoup de petits
// et quelques gros, en partie enterrés, hors des couloirs de tir et du
// pied des arbres ; essais : nombre de tirages.
func (p *Partie) semerRochers(graine uint64, portee, largeur float64, essais int) {
	alea := rand.New(rand.NewPCG(graine, 13))
	for range essais {
		x := p.Oeil.X - 60 + alea.Float64()*(portee+220)
		z := (alea.Float64()*2 - 1) * largeur
		u := alea.Float64()
		r := 0.35 + 2.6*u*u*u
		if p.degage(x, z) < r+3 {
			continue
		}
		libre := true
		for _, a := range p.Arbres {
			if math.Hypot(a.Pied.X-x, a.Pied.Z-z) < r+a.Rayon+0.5 {
				libre = false
				break
			}
		}
		if !libre {
			continue
		}
		aplat := 0.45 + 0.4*alea.Float64()
		y := p.Relief.Hauteur(x, z) + r*aplat*0.35
		p.Rochers = append(p.Rochers, monde.Rocher{Centre: balistique.Vec3{X: x, Y: y, Z: z}, Rayon: r, Aplat: aplat})
	}
}

// planterForet couvre la vallée de cèdres, sauf dans les couloirs de tir.
func (p *Partie) planterForet(graine uint64, portee, largeur float64) {
	alea := rand.New(rand.NewPCG(graine, 7))
	for range 5000 {
		x := p.Oeil.X - 60 + alea.Float64()*(portee+220)
		z := (alea.Float64()*2 - 1) * largeur
		a := monde.Arbre{
			Rayon:    0.18 + 0.22*alea.Float64(),
			Hauteur:  12 + 16*alea.Float64(),
			Couronne: 2.5 + 2*alea.Float64(),
		}
		if p.degage(x, z) < a.Couronne+2 {
			continue
		}
		proche := false
		for _, b := range p.Arbres {
			if math.Hypot(b.Pied.X-x, b.Pied.Z-z) < 0.8*(a.Couronne+b.Couronne) {
				proche = true
				break
			}
		}
		if proche {
			continue
		}
		a.Pied = balistique.Vec3{X: x, Y: p.Relief.Hauteur(x, z) - 0.2, Z: z}
		p.Arbres = append(p.Arbres, a)
	}
}

// batirVille dresse des immeubles devant et autour de la tour, en laissant
// libres les rues par où passent les lignes de visée.
func (p *Partie) batirVille(graine uint64, portee float64) {
	alea := rand.New(rand.NewPCG(graine, 11))
	for range 3000 {
		x := p.Oeil.X - 200 + alea.Float64()*(portee+320)
		z := (alea.Float64()*2 - 1) * 280
		typ, quart := tirerType(alea.Float64()), alea.IntN(4)
		t := TypesImmeubles[typ]
		lx, lz, haut := t.Longueur, t.Largeur, t.Hauteur()
		if quart%2 == 1 {
			lx, lz = lz, lx
		}
		if p.degage(x, z) < math.Hypot(lx, lz)/2+4 {
			continue
		}
		k := monde.Bloc{
			Min:  balistique.Vec3{X: x - lx/2, Z: z - lz/2},
			Max:  balistique.Vec3{X: x + lx/2, Z: z + lz/2},
			Type: typ, Quart: quart,
		}
		libre := true
		for _, b := range p.Blocs {
			if k.Min.X < b.Max.X+6 && k.Max.X > b.Min.X-6 && k.Min.Z < b.Max.Z+6 && k.Max.Z > b.Min.Z-6 {
				libre = false
				break
			}
		}
		if !libre {
			continue
		}
		bas := math.Min(math.Min(p.Relief.Hauteur(k.Min.X, k.Min.Z), p.Relief.Hauteur(k.Max.X, k.Max.Z)),
			math.Min(p.Relief.Hauteur(k.Min.X, k.Max.Z), p.Relief.Hauteur(k.Max.X, k.Min.Z)))
		k.Min.Y, k.Max.Y = bas-2, bas+haut
		p.Blocs = append(p.Blocs, k)
	}
}
