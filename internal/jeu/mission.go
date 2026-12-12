package jeu

import "math"

// Une mission donne un but à la partie : des cibles à toucher, un nombre
// de cartouches, des cibles interdites (un civil, une maison : Nasrin l'a
// dit), et ce que disent les personnages, au début et selon les tirs.

// Replique : une phrase d'un personnage.
type Replique struct {
	Qui, Texte string
}

// Evenement : ce qui fait parler un personnage pendant la mission.
type Evenement int

const (
	PremierTir    Evenement = iota // le premier coup part
	Manque                         // un coup ne touche rien
	Touche                         // un coup touche la cible Cible du déclencheur
	DerniereBalle                  // il ne reste qu'une cartouche
	Reussite                       // tous les objectifs sont atteints
	Echec                          // la mission est perdue
	// ManqueHaut : un coup manque en passant au-dessus de la cible visée
	// (de plus de SeuilHaut) ; s'il n'a rien à dire, c'est un Manque.
	ManqueHaut
	PremierObjectif // le premier objectif est atteint
	// ManqueBas : comme ManqueHaut, en passant au-dessous.
	ManqueBas
	// Repere : l'objectif d'observation d'indice Cible est atteint.
	Repere
	// ChoixOuvert : il ne reste que le dernier objectif, et on peut choisir
	// de baisser le fusil (Mission.Choix).
	ChoixOuvert
	// Baisse : le tireur a baissé le fusil plutôt que de tirer le dernier coup.
	Baisse
	// Riposte : une balle de l'adversaire arrive près du poste.
	Riposte
	// EstimeJuste, EstimeFaux : la distance choisie pour l'objectif
	// d'estimation d'indice Cible est la bonne, ou non.
	EstimeJuste
	EstimeFaux
)

// Les fins d'une mission à choix (Mission.Fin).
const (
	FinTir    = "tir"    // le dernier objectif est atteint
	FinBaisse = "baisse" // le tireur a baissé le fusil
)

// Estimation : un objectif atteint en estimant la distance d'un objet de
// taille connue, avec l'échelle du réticule : la distance, en m, vaut la
// taille, en m, fois mille, divisée par l'angle, en millièmes. Le tireur
// regarde l'objet (Point, à Rayon m près) et choisit l'une des trois
// distances de Choix ; Bonne est l'indice de la juste.
type Estimation struct {
	Point  vec
	Rayon  float64
	Choix  [3]float64
	Bonne  int
	Essais int // les mauvaises réponses
}

// Observation : un objectif atteint en gardant le réticule, dans la
// lunette, sur un point (un homme, un reflet) pendant Duree s ; on ne tire
// pas.
type Observation struct {
	Point vec
	// Rayon : jusqu'où, en m autour du point, le réticule compte.
	Rayon, Duree float64
	tenu         float64
}

// ZoneCalme : là où un impact se fait entendre (des gardes autour d'un
// feu) : une balle qui tombe à moins de Rayon m de Centre fait échouer la
// mission.
type ZoneCalme struct {
	Centre vec
	Rayon  float64
	Raison string
}

// SeuilHaut : au-delà de cet écart au-dessus du centre, en m, un coup
// manqué est « haut ».
const SeuilHaut = 0.2

// Declencheur : des répliques dites quand l'événement arrive, une fois
// (ou à chaque fois si Toujours).
type Declencheur struct {
	Quand     Evenement
	Cible     int // pour Touche : l'indice de la cible ; pour Repere : de l'objectif
	Repliques []Replique
	Toujours  bool
	dit       bool
}

// Objectif : toucher une cible, ou en observer une (Observe non nil, Cible
// à −1).
type Objectif struct {
	Texte   string
	Cible   int
	Observe *Observation
	Estime  *Estimation
	Fait    bool
}

// EtatMission : en cours, réussie ou échouée.
type EtatMission int

const (
	EnCours EtatMission = iota
	Reussie
	Echouee
)

// Mission : son déroulement. Elle se construit avec une fonction de
// Missions, pour une partie dont elle connaît les cibles.
type Mission struct {
	ID, Titre  string
	Briefing   []Replique
	Objectifs  []Objectif
	Cartouches int   // 0 : autant qu'on veut
	Interdites []int // cibles qu'il ne faut jamais toucher
	Raisons    map[int]string
	// ObjetsInterdits : les objets qu'il ne faut jamais toucher (un homme,
	// un camion du convoi), et ce qu'on en dit.
	ObjetsInterdits map[int]string
	Calme           []ZoneCalme
	Repliques       []Declencheur
	// Choix : le dernier objectif se choisit : quand c'est le seul qui
	// reste, on peut aussi baisser le fusil (Baisser), et la mission est
	// réussie autrement. Fin dit laquelle.
	Choix bool
	// Ripostes : après ces coups (1 = le premier), une balle de
	// l'adversaire arrive en RipostePos, un peu plus tard.
	Ripostes   []int
	RipostePos vec
	// Silence : si non vide, on ne tire pas : le premier coup qui part fait
	// échouer la mission, pour cette raison.
	Silence string

	Etat   EtatMission
	Raison string // pourquoi elle a échoué, en minuscules et sans point
	Fin    string // pour une mission à choix réussie : FinTir ou FinBaisse
	Coups  int
	aDire  []Replique
	choix  bool // le choix est ouvert
	// riposte : une riposte est due (le coup qui l'appelle est parti).
	riposte bool
}

// Restantes renvoie le nombre de cartouches qui restent, ou −1 sans limite.
func (m *Mission) Restantes() int {
	if m.Cartouches == 0 {
		return -1
	}
	return max(0, m.Cartouches-m.Coups)
}

// PeutTirer : la mission continue et il reste une cartouche.
func (m *Mission) PeutTirer() bool { return m.Etat == EnCours && m.Restantes() != 0 }

// Repliquer renvoie la prochaine réplique à dire, s'il y en a une.
func (m *Mission) Repliquer() (Replique, bool) {
	if len(m.aDire) == 0 {
		return Replique{}, false
	}
	r := m.aDire[0]
	m.aDire = m.aDire[1:]
	return r, true
}

// EnAttente renvoie le nombre de répliques qui restent à dire.
func (m *Mission) EnAttente() int { return len(m.aDire) }

// dire met en attente les répliques de l'événement ; il dit s'il y en avait.
func (m *Mission) dire(ev Evenement, cible int) bool {
	dit := false
	for i := range m.Repliques {
		d := &m.Repliques[i]
		if d.Quand != ev || (ev == Touche && d.Cible != cible) || (d.dit && !d.Toujours) {
			continue
		}
		d.dit, dit = true, true
		m.aDire = append(m.aDire, d.Repliques...)
	}
	return dit
}

// tir compte un coup qui part.
func (m *Mission) tir() {
	m.Coups++
	if m.Silence != "" && m.Etat == EnCours {
		m.Etat, m.Raison = Echouee, m.Silence
		m.dire(Echec, -1)
		return
	}
	if m.Coups == 1 {
		m.dire(PremierTir, -1)
	}
	for _, k := range m.Ripostes {
		if k == m.Coups {
			m.riposte = true
		}
	}
}

// ChoixOuvert dit si l'on peut baisser le fusil.
func (m *Mission) ChoixOuvert() bool { return m.Etat == EnCours && m.choix }

// Baisser : le tireur baisse le fusil au lieu de tirer le dernier coup ;
// la mission est réussie, autrement. Sans choix ouvert, rien ne se passe.
func (m *Mission) Baisser() bool {
	if !m.ChoixOuvert() {
		return false
	}
	m.Etat, m.Fin = Reussie, FinBaisse
	m.dire(Baisse, -1)
	m.dire(Reussite, -1)
	return true
}

// EstimationVisee renvoie l'indice de l'objectif d'estimation, pas encore
// atteint, dont le réticule (la direction dir depuis oeil) est sur l'objet ;
// −1 s'il n'y en a pas.
func (m *Mission) EstimationVisee(oeil, dir vec) int {
	if m.Etat != EnCours {
		return -1
	}
	for k, o := range m.Objectifs {
		if o.Fait || o.Estime == nil {
			continue
		}
		v := o.Estime.Point.Sub(oeil)
		d := v.Norme()
		if math.Acos(math.Min(1, v.Dot(dir)/d)) <= o.Estime.Rayon/d {
			return k
		}
	}
	return -1
}

// Estimer répond à l'objectif d'estimation k par la distance d'indice i de
// ses choix. Une mauvaise réponse ne fait pas échouer : on recommence.
func (m *Mission) Estimer(k, i int) bool {
	if m.Etat != EnCours || k < 0 || k >= len(m.Objectifs) || m.Objectifs[k].Estime == nil || m.Objectifs[k].Fait {
		return false
	}
	o := &m.Objectifs[k]
	if i != o.Estime.Bonne {
		o.Estime.Essais++
		m.dire(EstimeFaux, k)
		return false
	}
	avant := m.faits()
	o.Fait = true
	m.dire(EstimeJuste, k)
	m.suite(avant)
	return true
}

// observer fait avancer les objectifs d'observation : le réticule (la
// direction dir depuis oeil) est-il sur leur point, dans la lunette ?
func (m *Mission) observer(oeil, dir vec, lunette bool, dt float64) {
	if m.Etat != EnCours {
		return
	}
	for k := range m.Objectifs {
		o := &m.Objectifs[k]
		if o.Fait || o.Observe == nil {
			continue
		}
		ob := o.Observe
		v := ob.Point.Sub(oeil)
		d := v.Norme()
		ecart := math.Acos(math.Min(1, v.Dot(dir)/d))
		if !lunette || ecart > math.Max(ob.Rayon/d, 0.001) {
			ob.tenu = 0
			continue
		}
		ob.tenu += dt
		if ob.tenu >= ob.Duree {
			avant := m.faits()
			o.Fait = true
			m.dire(Repere, k)
			m.suite(avant)
		}
	}
}

// impact tient compte d'un coup arrivé (la cible ou l'objet touché, −1
// sinon, et de combien il est passé au-dessus de la cible visée, en m) :
// objectif atteint, cible ou objet interdit touché, ou cartouches épuisées.
func (m *Mission) impact(cible, objet int, haut float64, pos vec) {
	if m.Etat != EnCours {
		return
	}
	echec := func(raison string) {
		m.Raison = raison
		m.Etat = Echouee
		m.dire(Echec, -1)
	}
	for _, i := range m.Interdites {
		if cible == i {
			echec(m.Raisons[i])
			return
		}
	}
	if r, ok := m.ObjetsInterdits[objet]; ok && objet >= 0 {
		echec(r)
		return
	}
	if cible < 0 {
		for _, z := range m.Calme {
			if pos.Sub(z.Centre).Norme() < z.Rayon {
				echec(z.Raison)
				return
			}
		}
	}
	avant := m.faits()
	switch {
	case cible >= 0:
		m.dire(Touche, cible)
		for k := range m.Objectifs {
			if m.Objectifs[k].Cible == cible {
				m.Objectifs[k].Fait = true
			}
		}
	case haut > SeuilHaut && m.dire(ManqueHaut, -1):
	case haut < -SeuilHaut && m.dire(ManqueBas, -1):
	default:
		m.dire(Manque, -1)
	}
	if m.suite(avant) {
		return
	}
	switch {
	case m.Restantes() == 0 && m.choix:
		// Plus de quoi tirer : il ne reste qu'à baisser le fusil.
		m.Baisser()
	case m.Restantes() == 0:
		m.Etat = Echouee
		m.Raison = "plus de cartouches"
		m.dire(Echec, -1)
	case m.Restantes() == 1:
		m.dire(DerniereBalle, -1)
	}
}

// suite tient compte des objectifs atteints (avant : combien l'étaient) :
// le premier, le choix qui s'ouvre, la réussite. Elle dit si la mission
// est finie.
func (m *Mission) suite(avant int) bool {
	faits := m.faits()
	if avant == 0 && faits > 0 {
		m.dire(PremierObjectif, -1)
	}
	n := len(m.Objectifs)
	if faits == n {
		m.Etat = Reussie
		if m.Choix {
			m.Fin = FinTir
		}
		m.dire(Reussite, -1)
		return true
	}
	if m.Choix && !m.choix && faits == n-1 && !m.Objectifs[n-1].Fait {
		m.choix = true
		m.dire(ChoixOuvert, -1)
	}
	return false
}

// faits renvoie le nombre d'objectifs atteints.
func (m *Mission) faits() int {
	n := 0
	for _, o := range m.Objectifs {
		if o.Fait {
			n++
		}
	}
	return n
}
