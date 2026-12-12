package jeu

import "fmt"

// Missions : les missions du jeu, par identifiant ; chacune se construit
// pour la partie de son stand, dont elle connaît les cibles.
var Missions = map[string]func(p *Partie) *Mission{
	"chapitre1": lecon,
	"chapitre2": routeEnLacets, "chapitre3": airMince, "chapitre4": nuitSansLune, "chapitre5": valleeContreVallee,
	"chapitre6": lEcho, "epilogue": epilogue, "prologue": prologue,
}

// routeEnLacets : le chapitre 2. Depuis la crête, Lina met hors d'usage
// la radio, le générateur et le pick-up des Hommes du Col, sans toucher un
// homme ni le convoi.
func routeEnLacets(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	m := &Mission{
		ID: "chapitre2", Titre: "La route en lacets",
		Cartouches: 10,
		Briefing: []Replique{
			g("Le convoi attend sous le troisième lacet. Ils ont barré la route avec des fûts."),
			l("Ils sont combien ?"),
			g("Deux au barrage. On ne tire pas sur eux. On leur enlève de quoi tenir la route."),
			g("La radio d'abord : sans elle, le Collecteur n'apprendra rien avant demain. Le générateur qui la charge. Et le moteur du pick-up, pour qu'ils redescendent à pied."),
			g("Tu tires vers le bas. Ce qui compte pour la hausse, c'est la distance à plat, pas celle de la ligne de visée. Le tambour, règle-le court."),
			g("Et regarde les cerfs-volants de Bilal. Ici, le vent remonte la vallée."),
			l("Dix cartouches."),
			g("Neuf de trop, si tu lis bien le vent."),
		},
		Repliques: []Declencheur{
			{Quand: Manque, Repliques: []Replique{g("La balle ne ment pas. C'est toi qui mens sur le vent.")}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière. Attends que les cerfs-volants se calment.")}},
			{Quand: Reussite, Repliques: []Replique{
				g("Regarde-les. Ils ramassent leurs affaires."),
				l("Personne n'a été touché."),
				g("C'est pour ça qu'ils partent. Le convoi peut monter."),
			}},
			{Quand: Echec, Repliques: []Replique{g("On rentre. Le convoi attendra demain, et nous aussi, on en reparlera.")}},
		},
		ObjetsInterdits: map[int]string{},
	}
	textes := map[string][2]string{
		"pickup":     {"Casser le moteur du pick-up", "Le moteur. Ils redescendront à pied, comme tout le monde."},
		"radio":      {"Faire taire la radio", "La radio. Le Collecteur peut toujours appeler."},
		"generateur": {"Arrêter le générateur", "Le générateur. Ils auront froid cette nuit."},
	}
	for i, c := range p.Cibles {
		if !c.Materiel() {
			continue
		}
		t := textes[p.Objets[c.Objet].Modele]
		m.Objectifs = append(m.Objectifs, Objectif{Texte: t[0], Cible: i})
		m.Repliques = append(m.Repliques, Declencheur{Quand: Touche, Cible: i, Repliques: []Replique{g(t[1])}})
	}
	for i, o := range p.Objets {
		switch o.Modele {
		case "homme":
			m.ObjetsInterdits[i] = "un homme a été touché"
		case "camion":
			m.ObjetsInterdits[i] = "le convoi a été touché"
		}
	}
	return m
}

// lecon : le chapitre 1. Trois plaques à 50, 100 et 150 m, dix cartouches
// de .22 LR, et Grigori qui regarde par-dessus l'épaule.
func lecon(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	m := &Mission{
		ID: "chapitre1", Titre: "La leçon du vieil homme",
		Cartouches: 10,
		Briefing: []Replique{
			g("Trois plaques : cinquante, cent, cent cinquante mètres. La TOZ est réglée à cinquante."),
			g("Avant de toucher au tambour, regarde les drapeaux. Ils te disent le vent ; la balle te dira si tu les as écoutés."),
			g("Dix cartouches. Pas une de plus : à la .22, on apprend à compter."),
			{"Lina", "Et le carnet ?"},
			g("Il se remplit tout seul. Tab pour l'ouvrir. Lis-le avant chaque coup."),
		},
		Repliques: []Declencheur{
			{Quand: Manque, Repliques: []Replique{g("La balle ne ment pas. C'est toi qui mens sur le vent.")}},
			{Quand: Touche, Cible: 0, Repliques: []Replique{g("Cinquante. Le zéro est bon ; le reste dépend de toi.")}},
			{Quand: Touche, Cible: 1, Repliques: []Replique{g("Cent. Tu as vu combien elle descend déjà ?")}},
			{Quand: Touche, Cible: 2, Repliques: []Replique{g("Cent cinquante, à la .22. Peu de gens la touchent du premier coup.")}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière cartouche. Respire. Attends que le drapeau retombe.")}},
			{Quand: Reussite, Repliques: []Replique{g("Bien. Note le réglage de chaque plaque : demain le vent sera différent, mais ta main s'en souviendra.")}},
			{Quand: Echec, Repliques: []Replique{g("Ce n'est rien. Le carnet garde tes erreurs ; c'est à ça qu'il sert. On recommence.")}},
		},
	}
	for i, c := range p.Cibles {
		m.Objectifs = append(m.Objectifs, Objectif{Texte: fmt.Sprintf("Toucher la %s", minuscule(c.Nom)), Cible: i})
	}
	return m
}

// minuscule met la première lettre en minuscule (« Plaque de 50 m » →
// « plaque de 50 m »).
func minuscule(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 'a' - 'A'
	}
	return string(r)
}

// airMince : le chapitre 3. La table de Lina a été calculée au niveau de
// la mer ; à 3 000 m, l'air freine moins la balle, et vers le haut la
// pesanteur la fait moins tomber : la table fait tirer haut. Grigori est
// blessé par un tireur que personne n'entend.
func airMince(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	m := &Mission{
		ID: "chapitre3", Titre: "L'air mince",
		Cartouches: 10,
		Briefing: []Replique{
			g("Le relais est sur la pente, en face. C'est par lui que le Collecteur parle à ses hommes, de l'autre côté du col."),
			l("Le panneau solaire, la parabole, et le boîtier sur le mât."),
			g("Et l'homme qui le garde. Lui, tu le laisses."),
			l("Ta SVD ?"),
			g("Elle reste avec moi. Aujourd'hui, c'est ta .308, et ta table."),
			l("Je l'ai calculée avant de partir. Elle ne m'a jamais trompée."),
			g("Tu l'as calculée au bord de la mer. Ici, on est à trois mille mètres : l'air est mince, il freine moins la balle."),
			g("Et tu tires vers le haut. Tire, regarde où elle va, et crois la balle plutôt que le papier."),
		},
		Repliques: []Declencheur{
			{Quand: ManqueHaut, Repliques: []Replique{
				g("Haut. Ta table ne connaît pas cet air-là : la balle tombe moins qu'au bord de la mer."),
				g("Et vers le haut, compte la distance à plat, pas celle de la ligne. Corrige d'après l'impact (T)."),
			}},
			{Quand: Manque, Repliques: []Replique{g("La balle ne ment pas. C'est toi qui mens sur le vent.")}},
			{Quand: PremierObjectif, Repliques: []Replique{
				g("…"),
				l("Grigori ?"),
				g("Le bras. Ce n'est rien."),
				l("Je n'ai pas entendu de coup."),
				g("Moi non plus. Finis. Vite, et reste à plat."),
			}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière. Ne regarde plus ta table, regarde où sont allées les autres.")}},
			{Quand: Reussite, Repliques: []Replique{
				l("C'est fini. Montre-moi ce bras."),
				g("Prends le carnet. Mes pages valent mieux que ta table, ici."),
				g("Celui qui a tiré n'a pas fait de bruit. J'ai connu quelqu'un qui tirait comme ça."),
			}},
			{Quand: Echec, Repliques: []Replique{g("On redescend. La montagne sera encore là demain.")}},
		},
		ObjetsInterdits: map[int]string{},
	}
	textes := map[string][2]string{
		"panneau":  {"Briser le panneau solaire", "Le panneau. Plus de courant demain matin."},
		"parabole": {"Crever la parabole", "La parabole. Ils n'entendront plus la vallée d'en face."},
		"relais":   {"Faire taire le relais", "Le relais. Le Collecteur parle dans le vide."},
	}
	for i, c := range p.Cibles {
		if !c.Materiel() {
			continue
		}
		t := textes[p.Objets[c.Objet].Modele]
		m.Objectifs = append(m.Objectifs, Objectif{Texte: t[0], Cible: i})
		m.Repliques = append(m.Repliques, Declencheur{Quand: Touche, Cible: i, Repliques: []Replique{g(t[1])}})
	}
	for i, o := range p.Objets {
		if o.Modele == "homme" {
			m.ObjetsInterdits[i] = "un homme a été touché"
		}
	}
	return m
}

// nuitSansLune : le chapitre 4. Éteindre les deux projecteurs du camp et
// faire taire la radio, à la VSS, sans qu'une balle tombe près du feu des
// gardes : dans le noir, les démineurs sortiront de la tente.
func nuitSansLune(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	m := &Mission{
		ID: "chapitre4", Titre: "Nuit sans lune",
		Cartouches: 10,
		Briefing: []Replique{
			g("Ils les gardent dans la tente, au fond du camp. Tes quatre démineurs."),
			l("Et les gardes ?"),
			g("Deux, au feu. Ils ne dorment pas, mais hors de la lumière, ils ne voient rien."),
			g("Les deux projecteurs, et la radio près du feu. Dans le noir, tes démineurs sortiront par derrière."),
			l("Avec la VSS, ils n'entendront pas le coup."),
			g("Ils entendront la balle, si elle tombe près d'eux. Pas un impact autour du feu."),
			g("Et elle est lente, cette balle : à deux cents mètres, elle tombe de deux mètres. Le tambour, règle-le juste."),
			l("Ton bras ?"),
			g("Il tient les jumelles. C'est tout ce qu'on lui demande."),
		},
		Repliques: []Declencheur{
			{Quand: ManqueBas, Repliques: []Replique{g("Bas. Elle a eu tout le temps de tomber. Remonte le tambour.")}},
			{Quand: ManqueHaut, Repliques: []Replique{g("Haut. Tu as trop donné au tambour.")}},
			{Quand: Manque, Repliques: []Replique{g("Respire. Ils n'ont rien entendu.")}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière. Si tu la manques, on reviendra une autre nuit.")}},
			{Quand: Reussite, Repliques: []Replique{
				g("Regarde derrière la tente."),
				l("Ils sortent. Un, deux… quatre. Ils sont quatre."),
				g("Personne n'a tiré sur personne. Rentrons, avant qu'ils ne rallument."),
			}},
			{Quand: Echec, Repliques: []Replique{g("Ils sont debout. On recule, doucement. Une autre nuit.")}},
		},
		ObjetsInterdits: map[int]string{},
	}
	textes := map[string][2]string{
		"Le projecteur du mât":      {"Éteindre le projecteur du mât", "Un. Ils regardent la lampe, pas vers nous."},
		"La radio":                  {"Faire taire la radio", "La radio. Personne ne viendra les aider."},
		"Le projecteur de la tente": {"Éteindre le projecteur de la tente", "La tente est dans le noir."},
	}
	for i, c := range p.Cibles {
		if !c.Materiel() {
			continue
		}
		t := textes[c.Nom]
		m.Objectifs = append(m.Objectifs, Objectif{Texte: t[0], Cible: i})
		m.Repliques = append(m.Repliques, Declencheur{Quand: Touche, Cible: i, Repliques: []Replique{g(t[1])}})
	}
	for i, o := range p.Objets {
		switch o.Modele {
		case "homme":
			m.ObjetsInterdits[i] = "un garde a été touché"
		case "tente":
			m.ObjetsInterdits[i] = "la tente des démineurs a été touchée"
		}
	}
	if f, ok := p.feuDuCamp(); ok {
		m.Calme = []ZoneCalme{{Centre: f, Rayon: 4.5, Raison: "une balle est tombée près des gardes"}}
	}
	return m
}

// valleeContreVallee : le chapitre 5. Au-delà de 1 200 m, trois vents ; le
// conseil ne connaît que celui du poste. Au premier objectif atteint,
// Grigori reconnaît l'homme de la crête : l'Écho, c'est Youssef, son fils.
func valleeContreVallee(p *Partie) *Mission {
	g := func(t string) Replique { return Replique{"Grigori", t} }
	l := func(t string) Replique { return Replique{"Lina", t} }
	m := &Mission{
		ID: "chapitre5", Titre: "Vallée contre vallée",
		Cartouches: 10,
		Briefing: []Replique{
			g("En face, sur l'autre versant, ils ont monté une mitrailleuse. D'ici, elle tient la centrale et la route."),
			l("Mille deux cents mètres. Plus."),
			g("C'est pour ça qu'on a sorti la .338. Et c'est pour ça qu'il faut lire trois vents, pas un."),
			g("Sur notre versant, l'air descend. Au fond, l'après-midi, il remonte la rivière, à contre-sens. En face, il tourne encore. Chaque drapeau dit le vent de sa zone."),
			g("Et la chaleur fait onduler l'air dans la lunette. Ce qui ondule, c'est le vent de là-bas, pas d'ici."),
			l("Ton conseil ne vaut que pour ici, alors."),
			g("Mon carnet dit : au fond, compter le double. Le reste, ce sont tes yeux."),
			g("La mitrailleuse d'abord, le générateur, puis le moteur du pick-up. Les hommes, on les laisse."),
		},
		Repliques: []Declencheur{
			{Quand: Manque, Repliques: []Replique{g("Regarde où elle est tombée. Le fond l'a poussée, pas notre vent.")}},
			{Quand: ManqueHaut, Repliques: []Replique{g("Haut. La chaleur porte la balle, ici.")}},
			{Quand: ManqueBas, Repliques: []Replique{g("Bas. À cette distance, un dixième de millième, c'est une main.")}},
			{Quand: PremierObjectif, Repliques: []Replique{
				g("Attends. Sur la crête, au-dessus du pick-up. Celui qui ne bouge pas."),
				l("Je le vois. Il nous regarde."),
				g("Il a la joue posée sur la crosse comme je l'apprenais. Et le fusil sur un sac, pas sur un bipied."),
				g("C'est Youssef. C'est mon fils."),
				l("L'Écho ? Ton fils ?"),
				g("Parti il y a quinze ans. Finis le travail. On parlera après."),
			}},
			{Quand: DerniereBalle, Repliques: []Replique{g("Dernière. Attends que les drapeaux du fond retombent.")}},
			{Quand: Reussite, Repliques: []Replique{
				g("Il nous a regardés faire. Il aurait pu tirer."),
				l("Pourquoi il ne l'a pas fait ?"),
				g("Parce que je lui ai appris à attendre son vent. Ce sera au col, Lina. C'est là qu'il nous attendra."),
			}},
			{Quand: Echec, Repliques: []Replique{g("On redescend. La vallée sera encore là, et lui aussi.")}},
		},
		ObjetsInterdits: map[int]string{},
	}
	textes := map[string][2]string{
		"mitrailleuse": {"Faire taire la mitrailleuse", "La mitrailleuse. La centrale respire."},
		"generateur":   {"Arrêter le générateur", "Le générateur."},
		"pickup":       {"Casser le moteur du pick-up", "Le moteur. Ils redescendront à pied."},
	}
	for i, c := range p.Cibles {
		if !c.Materiel() {
			continue
		}
		t := textes[p.Objets[c.Objet].Modele]
		m.Objectifs = append(m.Objectifs, Objectif{Texte: t[0], Cible: i})
		m.Repliques = append(m.Repliques, Declencheur{Quand: Touche, Cible: i, Repliques: []Replique{g(t[1])}})
	}
	for i, o := range p.Objets {
		if o.Modele == "homme" {
			m.ObjetsInterdits[i] = "un homme a été touché"
		}
	}
	return m
}
