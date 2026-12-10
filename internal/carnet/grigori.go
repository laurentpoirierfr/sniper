package carnet

// Page : une page écrite d'avance dans le carnet.
type Page struct {
	Titre string
	Texte []string // paragraphes
}

// Grigori : les pages que le vieil homme a écrites dans le carnet, avant de
// le donner. Elles reprennent ce que le jeu calcule, dans ses mots.
var Grigori = []Page{
	{"Le zéro", []string{
		"Une arme ne tire pas où l'on regarde. La lunette est au-dessus du canon et la balle tombe dès qu'elle sort : on règle l'arme pour que les deux se croisent à une distance, le zéro. Pour la TOZ, 50 m. Pour le Dragounov, 100 m.",
		"Avant tout, vérifie le zéro, à plat et par air calme. Trois balles, pas une. Si elles se groupent à côté, c'est l'arme. Si elles s'éparpillent, c'est toi.",
	}},
	{"La hausse", []string{
		"Au-delà du zéro, la balle passe sous le point visé. On monte la hausse : un repère du tambour par centaine de mètres sur la PSO, des clics sur les lunettes occidentales. Un millième, c'est un mètre à mille mètres, dix centimètres à cent.",
		"Le tambour est gravé pour une munition. Avec une autre, il ment, et d'autant plus que la cible est loin. Note ce qui a touché : ce sont tes données, pas celles de l'usine.",
	}},
	{"Lire le vent", []string{
		"Le vent se lit à l'horloge : midi devant toi, trois heures à droite. Un vent de trois heures pousse la balle vers la gauche, de toute sa force ; un vent de une heure, de la moitié ; un vent de midi, presque pas.",
		"Regarde les drapeaux au départ, les herbes au milieu, et le mirage dans la lunette, là où est la cible : c'est là-bas que le vent compte, pas sur ta joue. Le mirage qui file à droite, c'est du vent de gauche. Le mirage qui bout sur place, c'est le calme, ou un vent qui vient de face.",
		"Tire entre les rafales. Le vent change, ta dérive non.",
	}},
	{"En pente", []string{
		"Vers le haut ou vers le bas, c'est pareil : la balle tombe moins qu'à plat, parce que la pesanteur ne travaille que sur la distance horizontale. Prends la hausse de la distance multipliée par le cosinus de l'angle.",
		"À 30 degrés, c'est 87 % de la hausse. Depuis un toit ou une crête, le débutant tire trop haut. Toujours.",
	}},
	{"L'air", []string{
		"En montagne, l'air est léger : la balle garde sa vitesse et tombe moins. À 2 200 m, il faut moins de hausse qu'au bord de la mer. Le froid fait l'inverse : l'air froid est lourd, la balle freine et tombe plus.",
		"La même arme, le même jour, ne tire pas pareil le matin froid et l'après-midi chaud. Note l'altitude et la température à côté de chaque tir.",
	}},
	{"La lunette", []string{
		"Mets l'œil au centre. Si une ombre mord le bord du champ, ta tête n'est pas droite, et le réticule glisse sur la cible : c'est la parallaxe. Sur la lunette qui a une molette, règle-la sur la distance de la cible ; sur les autres, garde la tête toujours à la même place sur la crosse.",
		"Le réticule éclairé aide au crépuscule et sous la pluie. En plein jour, éteins-le : il mange la cible.",
	}},
	{"Le lâcher", []string{
		"Respire, expire à moitié, retiens. Pas plus de six secondes : après, le corps proteste et tout tremble. Si le coup n'est pas parti, respire et recommence.",
		"Le coup doit te surprendre. Celui qui décide du moment tire le doigt, et le doigt tire l'arme.",
	}},
	{"Le carnet", []string{
		"Chaque tir : la distance, le vent, la hausse, où est allée la balle. Celui qui ne note pas recommence ses erreurs. Celui qui note finit par connaître son arme mieux que celui qui l'a faite.",
		"Écris aussi ce que tu as compris. Dans un an, tu l'auras oublié.",
	}},
}
