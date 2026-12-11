package jeu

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
)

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
	Cible     int // pour Touche : l'indice de la cible
	Repliques []Replique
	Toujours  bool
	dit       bool
}

// Objectif : toucher une cible.
type Objectif struct {
	Texte string
	Cible int
	Fait  bool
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

	Etat   EtatMission
	Raison string // pourquoi elle a échoué, en minuscules et sans point
	Coups  int
	aDire  []Replique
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
	if m.Coups == 1 {
		m.dire(PremierTir, -1)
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
	faits := m.faits()
	if avant == 0 && faits > 0 {
		m.dire(PremierObjectif, -1)
	}
	fini := faits == len(m.Objectifs)
	switch {
	case fini:
		m.Etat = Reussie
		m.dire(Reussite, -1)
	case m.Restantes() == 0:
		m.Etat = Echouee
		m.Raison = "plus de cartouches"
		m.dire(Echec, -1)
	case m.Restantes() == 1:
		m.dire(DerniereBalle, -1)
	}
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
