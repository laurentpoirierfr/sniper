package jeu

import "testing"

// La leçon de Grigori jouée pour de vrai : chaque plaque touchée avec le
// réglage conseillé coche son objectif, la mission réussit au troisième
// coup et Grigori le dit ; ensuite, on ne tire plus.
func TestLeconReussie(t *testing.T) {
	p := ouvrir(t, "grigori", OptionsStand{Mission: "chapitre1", SansTremblement: true, SansVent: true})
	m := p.Mission
	if m == nil || m.Titre == "" || len(m.Briefing) == 0 || len(m.Objectifs) != 3 || m.Restantes() != 10 {
		t.Fatalf("mission %+v", m)
	}
	for i := range p.Cibles {
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, ok := p.Conseiller()
		if !ok {
			t.Fatal("pas de conseil")
		}
		p.Appliquer(cs.Reglage)
		if imp, _ := tirerSur(t, p, i); imp.Cible != i {
			t.Fatalf("plaque %d manquée", i)
		}
		if !m.Objectifs[i].Fait {
			t.Fatalf("objectif %d non coché", i)
		}
	}
	if m.Etat != Reussie || m.Coups != 3 || m.Restantes() != 7 {
		t.Fatalf("état %v, %d coups", m.Etat, m.Coups)
	}
	var dit []string
	for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
		dit = append(dit, r.Texte)
	}
	// Une réplique par plaque touchée, puis celle de la réussite.
	if len(dit) != 4 || dit[3] != m.Repliques[5].Repliques[0].Texte {
		t.Fatalf("répliques : %q", dit)
	}
	if p.Tirer() {
		t.Fatal("on tire encore après la fin de la mission")
	}
}

// Les cartouches comptées, les répliques dites une seule fois, l'échec
// quand il n'en reste plus, et une cible interdite qui fait tout échouer.
func TestMissionRegles(t *testing.T) {
	g := func(s string) Replique { return Replique{"Grigori", s} }
	m := &Mission{
		Cartouches: 3,
		Objectifs:  []Objectif{{Cible: 0}, {Cible: 1}},
		Repliques: []Declencheur{
			{Quand: Manque, Repliques: []Replique{g("manqué")}},
			{Quand: DerniereBalle, Repliques: []Replique{g("dernière")}},
			{Quand: Echec, Repliques: []Replique{g("échec")}},
		},
	}
	for _, cible := range []int{-1, 0, -1} {
		if !m.PeutTirer() {
			t.Fatal("tir refusé trop tôt")
		}
		m.tir()
		m.impact(cible, -1, 0, vec{})
	}
	if m.Etat != Echouee || m.Raison == "" || m.PeutTirer() {
		t.Fatalf("après trois coups : %+v", m)
	}
	var dit []string
	for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
		dit = append(dit, r.Texte)
	}
	if len(dit) != 3 || dit[0] != "manqué" || dit[1] != "dernière" || dit[2] != "échec" {
		t.Fatalf("répliques : %q", dit)
	}

	n := &Mission{Objectifs: []Objectif{{Cible: 0}}, Interdites: []int{2}, Raisons: map[int]string{2: "une maison touchée"}}
	n.tir()
	n.impact(2, -1, 0, vec{})
	if n.Etat != Echouee || n.Raison != "une maison touchée" {
		t.Fatalf("cible interdite : %+v", n)
	}
	n.impact(0, -1, 0, vec{}) // trop tard : la mission est finie
	if n.Objectifs[0].Fait {
		t.Fatal("objectif coché après l'échec")
	}
}

// Chaque chapitre jouable a sa mission et son stand ; le premier est
// ouvert, les suivants attendent la réussite du précédent.
func TestChapitres(t *testing.T) {
	jamais := func(string) bool { return false }
	toujours := func(string) bool { return true }
	for i, c := range Chapitres {
		if c.Numero != i+1 || c.Titre == "" || c.Resume == "" {
			t.Fatalf("chapitre %d : %+v", i, c)
		}
		if c.Mission == "" {
			continue
		}
		p := ouvrir(t, c.Stand, c.Options())
		if p.Mission == nil || p.Mission.ID != c.Mission {
			t.Fatalf("chapitre %d : mission %+v", c.Numero, p.Mission)
		}
		if Ouvert(i, jamais) != (i == 0) || !Ouvert(i, toujours) {
			t.Fatalf("chapitre %d : ouverture", c.Numero)
		}
	}
	if Ouvert(len(Chapitres)-1, toujours) {
		t.Fatal("le dernier chapitre n'existe pas encore")
	}
}

// Le chapitre 2 joué pour de vrai : les trois cibles de matériel touchées
// avec le réglage conseillé, la mission réussit et Grigori finit sur le
// convoi qui peut monter.
func TestRouteEnLacets(t *testing.T) {
	p := ouvrir(t, "lacets", OptionsStand{Mission: "chapitre2", SansTremblement: true, SansVent: true})
	m := p.Mission
	if len(m.Objectifs) != 3 || len(m.ObjetsInterdits) != 4 {
		t.Fatalf("%d objectifs, %d objets interdits", len(m.Objectifs), len(m.ObjetsInterdits))
	}
	for i := range p.Cibles {
		if err := p.Viser(i); err != nil {
			t.Fatal(err)
		}
		cs, _ := p.Conseiller()
		p.Appliquer(cs.Reglage)
		tirerSur(t, p, i)
	}
	if m.Etat != Reussie || m.Coups != 3 {
		t.Fatalf("état %v après %d coups, %+v", m.Etat, m.Coups, m.Objectifs)
	}
	var dernier string
	for r, ok := m.Repliquer(); ok; r, ok = m.Repliquer() {
		dernier = r.Texte
	}
	if dernier != "C'est pour ça qu'ils partent. Le convoi peut monter." {
		t.Fatalf("dernière réplique : %q", dernier)
	}
}

// Un homme ou un camion touché : la mission échoue, et dit pourquoi.
func TestRouteEnLacetsInterdits(t *testing.T) {
	for _, modele := range []string{"homme", "camion"} {
		p := ouvrir(t, "lacets", OptionsStand{Mission: "chapitre2"})
		for i, o := range p.Objets {
			if o.Modele == modele {
				p.Mission.tir()
				p.Mission.impact(-1, i, 0, vec{})
				break
			}
		}
		if p.Mission.Etat != Echouee || p.Mission.Raison == "" {
			t.Fatalf("%s touché : %+v", modele, p.Mission)
		}
	}
}
