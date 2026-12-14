# Le Carnet de Volkov

Jeu de tir de précision en 3D, en Go. Afghanistan, lunette russe, balistique réaliste.

## Jouer

```
make jouer                                          # les chapitres de l'histoire
make exercice                                       # le stand d'exercice : choix du stand, de l'arme et des conditions
make grigori                                        # le chapitre 1, sans passer par le choix
go run ./cmd/volkov -mode prologue                  # le prologue, aux jumelles
go run ./cmd/volkov -chapitre 1                     # un chapitre, même pas encore ouvert
go run ./cmd/volkov -chapitre 7 -fin baisse         # l'épilogue, comme si Lina avait baissé son fusil au chapitre 6
go run ./cmd/volkov -stand tour -calibre 308win -lunette tactique-525   # sans passer par le choix
go run ./cmd/volkov -stand montee -neige -temp -8   # le versant enneigé
go run ./cmd/volkov -calme                          # sans vent, pour régler l'arme
go run ./cmd/volkov -alt 3400 -temp -12 -vent 7 -heure 9 -rafales 3   # conditions données au lancement
go run ./cmd/volkov -calibre 308win -lunette tactique-525 -pluie 3     # sous une averse
```

| Commande | Action |
|---|---|
| Souris | viser |
| Clic droit | entrer dans la lunette ou en sortir |
| Clic gauche | tirer |
| ↑ ↓ | tourner le tambour (ou la tourelle) de hausse |
| ← → | tourner la tourelle de dérive |
| Molette | grossissement, sur une lunette à grossissement variable |
| Maj | retenir son souffle (six secondes, puis la visée tremble davantage) |
| C | caméra qui suit la balle au ralenti |
| Souris, molette (caméra qui suit la balle) | tourner autour de la balle, puis de l'impact ; reculer ou approcher. R : vue par défaut ; clic gauche : revenir au tireur |
| V | afficher ou masquer les aides (vent, cible visée, réglage conseillé) |
| Page ↑ ↓ | molette de parallaxe (lunette tactique), de 10 m à l'infini |
| L | intensité du réticule éclairé (éteint, puis 1 à 5) |
| R | régler la lunette comme conseillé pour la plaque visée |
| T | corriger d'après l'écart du dernier tir sur la plaque visée |
| N | nettoyer le canon (l'écouvillon) : il redevient propre, et son premier coup s'écartera |
| Tab | ouvrir ou refermer le carnet ; ← → tournent les pages |
| H | afficher ou masquer l'aide |
| Échap | revenir au choix de l'arme, ou quitter |
| F11 | plein écran |

### Les stands de tir

On choisit d'abord le stand, puis le calibre, la munition et la lunette dans des listes déroulantes. Les cibles sont partout les mêmes plaques d'acier suspendues, placées à leur distance en ligne droite depuis l'œil du tireur, dénivelé compris :

| Stand | Situation | Plaques |
|---|---|---|
| La vallée | fond presque plat, 2 200 m d'altitude | 10, de 100 à 1 000 m |
| La forêt de cèdres | couloirs de tir dans la forêt ; les troncs arrêtent la balle | 10, de 50 à 500 m |
| Le versant | tir vers le haut, de +12° à +30° | 8, de 100 à 800 m |
| La crête | tir vers le bas, de −25° à −14°, depuis le rebord | 8, de 100 à 800 m |
| La tour | sur le toit d'une tour de 60 m en lisière de ville ; les immeubles arrêtent la balle | 8 au sol, de 100 à 800 m, et 6 sur les toits, de 150 à 700 m |
| Le stand du vieil homme | le stand de Grigori, vallée étroite | 3, à 50, 100 et 150 m |

En pente, vers le haut comme vers le bas, la pesanteur ne courbe que la composante horizontale du trajet : il faut moins de hausse qu'à plat pour la même distance, à peu près dans le rapport du cosinus de l'angle (la règle du tireur). Chaque stand a sa météo, que l'on règle ensuite ; avec « Sol : enneigé », n'importe quel stand passe sous la neige, et sous 1 °C la pluie tombe en neige.

![La forêt de cèdres](assets/stand-foret.png)

![La tour : la ville vue du toit](assets/stand-tour.png)

À la tour, six plaques de plus sont posées au milieu des toits, de 150 à 700 m, un immeuble haut puis un bas, à l'écart de la cage d'escalier et des réservoirs : de 5 à 30 m au-dessus des rues, le tir descend de 5 à 27 %. Chaque plaque est choisie visible du poste, et les immeubles d'entre-deux arrêtent la balle : un entraînement au tir urbain, de toit à toit.

![Une plaque sur le toit d'une tour, à 351 m, dans la lunette à 12×](assets/stand-tour-toit.png)

![Le versant enneigé, tir vers le haut](assets/stand-versant-neige.png)

### Le carnet

Le carnet se garde d'une partie à l'autre, dans `~/.config/volkov/carnet.json` (le dossier de configuration de l'utilisateur ; `-carnet fichier` pour en choisir un autre, `-carnet aucun` pour ne rien garder). Chaque tir y est noté avec le stand, l'arme, la munition, la lunette, l'angle de tir, l'altitude, la température, le vent, le réglage et l'écart de la balle. Tab l'ouvre, ← et → tournent les pages :

- **Cette partie** : les tirs de la partie en cours ;
- **Données de tir** : pour l'arme, la munition et la lunette en main, la hausse moyenne des tirs qui ont touché à chaque distance, toutes parties confondues, ramenée à plat, avec le réglage correspondant de la lunette. Ce sont tes données, pas celles de l'usine ;
- **Mes notes** : on écrit, Entrée garde la note, datée ;
- **Les pages de Grigori** : le zéro, la hausse, lire le vent, en pente, l'air, la lunette, le lâcher, le carnet.

### Les détonations

Chaque cartouche a son propre son, calculé et non enregistré (`internal/acoustique`). La détonation est l'onde de choc des gaz à la sortie du canon : sa durée suit la racine cubique de l'énergie de la balle, si bien qu'une 12,7 mm gronde, grave et longue, quand une .22 LR claque. Une balle plus rapide que le son y ajoute son claquement ; la VSS et la munition subsonique de la .338, tirées avec un silencieux, ne laissent qu'un souffle étouffé et le bruit de la culasse. Le son revient ensuite des parois de la vallée, des immeubles ou du sol, chaque écho retardé par l'aller et retour à la vitesse du son du jour, plus faible et plus sourd quand il vient de loin ; la forêt réverbère, la vallée roule. Le bruit de l'impact revient lui aussi à la vitesse du son, qui dépend de la température.

### Les modèles 3D

Le poste de tir (la table en planches, les sacs de sable qui portent l'arme, la caisse de munitions, le carnet, les murets de sacs) et les fusils sont des modèles fabriqués par des scripts Python pour Blender, dans `blender/`. Le sol se couvre de touffes d'herbe (sèches, ou vertes en forêt), de buissons de la steppe, de genévriers et de plaques de cailloux (`blender/vegetation.py`), semés à chaque stand toujours de la même façon, hors des lignes de visée : rien de ce qui dépasse du sol ne masque une plaque, et la balle les traverse. Les herbes qui ploient au vent restent les mêmes, pour lire le vent. Ce qui sort du champ de la caméra, ou de la lunette, n'est pas dessiné. Les montagnes du fond viennent d'une carte du relief faite par `blender/montagnes.py` : le bruit fractal « en crêtes » de Blender, puis une érosion par gouttes d'eau qui creuse les ravines, affine les crêtes et dépose les éboulis à leur pied. Le jeu l'étire à la hauteur voulue autour de la vallée de chaque stand et la colore : roche en strates sur les pentes, éboulis, terre sur les replats, neige sur les plus hauts sommets ; la balle n'y va pas, la vallée où elle tombe ne change pas. Le ciel est un panorama calculé par Cycles (`blender/ciel.py`) : un ciel physique à 2 000 m, le soleil là où l'éclairage des modèles le place, et des cumulus qui s'effacent au loin ; sous la pluie, un ciel couvert. Le jeu le pose sur une voûte autour de l'œil, si bien qu'il suit le regard, et le teinte pour que son horizon ait la couleur de la brume où le relief se fond. La ville est faite de six types de bâtiments, des maisons basses en pisé aux barres à balcons et aux tours de béton de l'époque soviétique, en deux teintes chacun, tournés par quarts de tour, et de la tour du tireur ; leurs fenêtres sont de vraies ouvertures, et un test vérifie que chaque modèle a exactement les dimensions de la boîte sur laquelle bute la balle. Les rochers, des blocs de pierre éclatée en quatre variantes, sèches ou enneigées, parsèment les stands de montagne et la forêt hors des couloirs de tir ; ils arrêtent la balle. Les cèdres de la forêt sont des cèdres de l'Himalaya (*Cedrus deodara*), le cèdre des montagnes afghanes : trois variantes, sèches ou enneigées, que le jeu met à l'échelle de chaque arbre et dessine d'un seul appel par variante ; la balle, elle, bute toujours sur le tronc et la couronne de chaque arbre comme avant. Il y a un fusil par lunette, l'arme qui la porte dans le jeu : la .308 tactique, le Remington M24, le Dragounov, la VSS, le Mosin-Nagant et la TOZ-8M. Les formes sont simplifiées : les silhouettes et les couleurs de ces armes, pas des plans ; sauf le Dragounov, adapté d'un modèle détaillé (voir Crédits) : `blender/importer.py` lit son glTF sans numpy, reporte la couleur de ses textures sur les sommets, déduit la matière de chaque face (bois, métal, caoutchouc), le simplifie sous la limite de raylib et le place comme les autres ; l'éclairage du jeu se cuit par-dessus. `make svd` refait sa source depuis `blender/models/` (hors du dépôt). Les hommes et le pick-up viennent de même de modèles importés, un soldat et un Humvee (`make importes`) ; leurs gabarits sont leurs vraies dimensions, et un test vérifie que les modèles les ont. À l'œil nu, le fusil est à l'épaule, tête relevée : il suit le pointage, avec le tremblement, et recule au départ du coup. `make modeles` refait les fichiers `internal/rendu/modeles/*.glb`, embarqués dans le binaire : Blender n'est utile que pour les changer. Comme le terrain, chaque modèle porte son éclairage cuit dans les couleurs de ses sommets, et le brouillard du jeu s'applique par-dessus : le soleil, l'occlusion ambiante (la part du ciel que voit chaque sommet, qui assombrit les creux, les dessous et le pied des objets posés au sol) et les ombres portées d'une pièce sur l'autre, calculées par des rayons lancés dans le modèle, toujours dans les mêmes directions.

De près, à la lunette ou au poste, chaque matière a son grain : les fibres et les cernes du bois, la trame et les taches de la toile des sacs, les marbrures et la poussière du métal, les grains et les veines de la pierre, l'enduit et les taches du crépi, les touffes du feuillage, les sillons de l'écorce, le grain du cuir, du caoutchouc et des matières synthétiques. Le shader du jeu le calcule (`internal/rendu/grain.go`) dans le repère du modèle, si bien qu'il suit le modèle, et l'efface quand il devient plus fin qu'un pixel : au loin, rien ne scintille, et les modèles restent ce qu'ils étaient. Le `.glb` porte la matière de chaque pièce dans la coordonnée de texture de ses sommets ; l'export la déduit du nom du modèle et de la pièce (`blender/commun.py`, `matiere`), ou de la propriété « matiere » d'un objet (toile, bois, metal, pierre, crepi, vegetal, ecorce, cuir, caoutchouc, plastique, lisse). Pour juger un modèle de près, avec le shader du jeu :

```sh
go run ./cmd/vitrine -modele pickup-1              # la souris tourne, la molette approche, G montre ou cache le grain
go run ./cmd/vitrine -modele poste -distance 1.6 -site 40 -capture /tmp/poste.png
```

Pour le regarder dans Blender, sans lancer le jeu :

```sh
blender -b --factory-startup -P blender/poste.py -- /tmp/poste.glb /tmp/apercu.png -1.8,-2.4,2 0.6,0,0.8
```

Les modèles existent aussi en fichiers Blender, un par modèle, dans `blender/sources/` (`pickup-1.blend`, `rocher-1.blend`, `fusil-vss.blend`…) : on les ouvre dans Blender, la vue 3D montre les couleurs cuites, comme le jeu. On peut les retoucher (déplacer, déformer, ajouter des modificateurs ou des objets), puis refaire les `.glb` :

```sh
make exporter                # toutes les sources de blender/sources/ → internal/rendu/modeles/
make exporter M=pickup-1     # une seule
make sources                 # refait les sources et les modèles avec les scripts (écrase les retouches)
```

L'export (`blender/exporter.py`) applique les déplacements et les modificateurs, recuit l'éclairage des objets venus des scripts d'après leurs propriétés (couleur, trame, veine, matiere : panneau Objet, Propriétés personnalisées), garde les couleurs peintes d'un objet ajouté, et refait la version enneigée quand le modèle en a une. Il ne demande pas numpy. Sans retouche, il redonne exactement les mêmes `.glb` que les scripts. Le grain ajouté aux modèles leur a laissé exactement leurs formes et leurs couleurs.

### La lunette

Chaque cran s'entend : le clic sec des tourelles, le cran plus sourd du tambour et de la molette de parallaxe. Le réticule éclairé (PSO-1, lunette tactique) se règle de éteint à 5 : par temps sombre, sous la pluie ou en forêt, il ressort mieux.

La parallaxe : l'image de la cible ne se forme dans le plan du réticule qu'à la distance de mise au point de la lunette. Ailleurs, quand l'œil n'est pas centré derrière l'oculaire, l'image glisse sous le réticule et le tir part à côté, d'autant plus que l'objectif est grand et la cible loin de la distance de mise au point : jusqu'à 0,25 mrad, 25 cm à 1 000 m, pour la lunette tactique (objectif de 56 mm) réglée à 100 m. Une ombre en croissant au bord du champ montre que l'œil est décentré ; retenir son souffle stabilise la tête. Les lunettes militaires et la TOZ ont une mise au point fixe (300 m et 50 m) ; la lunette tactique a une molette, de 10 m à l'infini, qu'on règle sur la distance de la cible.

### Les jumelles

Partout où l'on tire, J lève les jumelles, et les baisse : des 8×30 au champ de 7°, bien plus large que la lunette à fort grossissement, tenues à main levée (le tremblement se voit). On y cherche les cibles, on lit les drapeaux et les cerfs-volants d'un bout à l'autre de la ligne, on repère un reflet. Leur échelle en millièmes, horizontale de −40 à +40 et verticale de 0 à 20, sert à estimer une distance : la taille en mètres, fois mille, divisée par les millièmes. On ne tire pas aux jumelles : le clic droit passe à la lunette, à la même visée. Le conseil (R) se donne aussi aux jumelles, pour la plaque visée.

![La vallée aux jumelles : les plaques, les drapeaux et l'échelle en millièmes](assets/stand-jumelles.png)

### Lire le vent

Outre les drapeaux, trois indicateurs disent d'où vient le vent et quelle est sa force, comme sur un vrai pas de tir :

- **le mirage**, dans la lunette à fort grossissement : l'air chauffé par le sol ondule. Les ondes défilent dans le sens du vent de travers, et « bouillent » sur place quand l'air est calme. Le mirage est fort par temps chaud et sec ; un vent de plus de 6 m/s l'aplatit, la pluie et la neige au sol l'effacent ;
- **les herbes**, au pied des plaques et le long des lignes de tir, qui se couchent dans le sens du vent et battent avec les rafales ;
- **la poussière** soulevée par le vent, qui file au ras du sol sur terrain sec quand il dépasse 3 m/s.

### Le réglage conseillé

Avec les aides (V), le jeu propose le réglage de la plaque visée, dans les unités de la lunette : clics de la tourelle, ou repère du tambour au quart près, et clics de dérive. Il le calcule en simulant le tir tel que le jeu le tire, avec la distance en ligne droite, l'angle de tir, l'air du stand, le vent du moment, la dérive gyroscopique et Coriolis, et cherche la hausse et la dérive qui mettent la balle au centre de la plaque. R règle la lunette ainsi. Après un tir, le carnet propose aussi la correction tirée de l'écart observé, comme le ferait un observateur : T l'applique. Les deux diffèrent quand les rafales changent le vent entre deux tirs. Sans les aides, à chacun de trouver son réglage.

### La balle qui tourne, la Terre qui tourne, l'arme qui disperse

Le canon rayé fait tourner la balle sur elle-même ; elle en tient sa stabilité, et elle dérive du côté où elle tourne : à droite, pour toutes les armes du jeu. Le facteur de stabilité vient de la formule de Miller (masse, diamètre, longueur de la balle, pas de rayure du canon, vitesse et densité de l'air), la dérive de celle de Litz, 1,25 (SG + 1,2) t^1,83 pouces. La longueur de la balle est estimée d'après sa masse ; le pas de rayure est celui des armes de chaque calibre (`internal/munitions/rayures.go`). Toutes les munitions sont stables, de 1,4 (la 105 gr en .243) à 4,7 (la 7,62×39) ; l'air mince de la montagne les stabilise encore. À 1 000 m, la .308 de 175 gr part de 36 cm à droite ; à 1 500 m, la .338 de 300 gr, de 84 cm, vent compris.

La Terre tourne sous la balle : à 36,5° de latitude nord, celle de la vallée, l'accélération de Coriolis (−2 Ω × v) la pousse à droite, de 7 cm à 1 000 m quelle que soit la direction, et, tirée vers l'est, elle tombe 10 cm moins bas que vers l'ouest. La ligne de tir des stands suit le nord.

Chaque arme disperse d'elle-même, même tenue parfaitement : l'angle de départ s'écarte au hasard, selon une loi normale, de quoi faire en moyenne, sur cinq coups, un groupe de 0,5 minute d'angle pour la .308 de Lina, 0,8 pour le M24, 1 pour la TOZ, 1,1 pour la SVD, 1,5 pour le Mosin et 2,5 pour la VSS (`internal/jeu/armes.go`), avec une munition de match ou de tireur d'élite. La munition s'y ajoute (`internal/munitions/qualite.go`) : le groupe est 1,3 fois plus large avec une munition de chasse ou standard, 1,4 avec la subsonique en .308, 1,6 avec la balle ordinaire de mitrailleuse ou de fusil d'assaut (LPS, 57-N-231, 7N6, M855, B-32) ; et la vitesse à la bouche varie d'un coup à l'autre, d'un écart type de 5 m/s pour une munition chargée avec soin à 12 m/s pour une munition de guerre, ce qui disperse en hauteur au loin : avec la 7N1 (7 m/s), 1,4 mm à 100 m, 14 cm à 800 m. Le conseil ne connaît que la vitesse nominale.

La poudre brûle plus vite quand elle est chaude : la vitesse à la bouche gagne ou perd, par degré au-dessus ou au-dessous de 15 °C, de 0,4 m/s pour une poudre de match peu sensible à 1 m/s pour une poudre de guerre. Les armes sont réglées à 15 °C ; au col, à −8 °C, la 7N1 part à 812 m/s au lieu de 830 et tombe, à 800 m, 34 cm plus bas. La poudre est à la température de l'air, plus un quart de la chaleur du canon, où la cartouche attend son tour. Le conseil connaît la température de l'air, comme un calculateur, et `go run ./cmd/table -temp -8` aussi (`-poudre` pour une autre température de poudre).

Le canon chauffe à chaque coup (4 °C ; un demi-degré pour la .22 de la TOZ) et revient à l'air en quelques minutes (constante de temps de six minutes). Chaud, il se dilate et se cintre : le point d'impact monte et part un peu de côté, de 0,008 mrad par degré pour le canon fin de la SVD, de 0,003 pour le canon lourd de la .308 de Lina, et le groupe s'élargit. Dix coups de SVD tirés d'affilée font 40 °C de plus et 27 mm plus haut à 100 m. Au-delà de 10 °C, l'air qui monte du canon fait onduler l'image dans la lunette, comme le mirage d'un sol chaud. La ligne de l'optique indique la chaleur du canon ; le conseil l'ignore : à chacun de laisser refroidir.

Le premier coup à canon froid ne tombe pas tout à fait avec les suivants : il s'écarte, d'un écart propre à chaque fusil, de 0,1 mrad pour la .308 de Lina et la TOZ à 0,35 pour le Mosin, toujours du même côté (avec la SVD, 29 mm à 100 m, en haut à gauche). Le canon est froid à moins de 2 °C de l'air : après quelques minutes sans tirer, le premier coup redevient un coup froid. La ligne de l'optique dit « canon froid ». Un canon qu'on vient de nettoyer (N, l'écouvillon) écarte son premier coup plus encore, vers le bas ; c'est pourquoi on tire d'abord une ou deux balles d'encrassement, et c'est ce que le tireur a fait avant d'arriver au poste. Le canon s'encrasse ensuite au fil des coups : au-delà de 30 coups pour la VSS, dont le silencieux encrasse vite, 40 pour le Mosin, 50 pour la TOZ, 60 pour la SVD, 80 pour la .308 et le M24, le groupe s'élargit peu à peu, jusqu'à 60 % de plus au double ; N le nettoie.

Le conseil (R) et `go run ./cmd/table` tiennent compte de la dérive gyroscopique et de Coriolis, comme un calculateur balistique ; les tambours de hausse et les tables des fiches, non : à 1 000 m, le repère 10 de la PSO-1 tombe à la bonne hauteur, mais un demi-mètre à droite.

### Les chapitres

Le jeu s'ouvre sur les chapitres de l'histoire, à côté du portrait de Lina, en pied sur un rocher au-dessus de la vallée, dans sa tenue de camouflage (`internal/rendu/modeles/lina.jpg`, embarqué dans le binaire). Le portrait reste entier à droite, devant la même image floue qui remplit la place libre. Chaque chapitre montre son arme, ce qu'on y apprend, et ce que le carnet en garde : pas encore joué, le nombre d'essais, ou la réussite avec le moins de cartouches qu'il a fallu. Un chapitre s'ouvre quand le précédent est réussi ; le prologue se joue si l'on veut, le chapitre 1 est ouvert d'emblée. Entrée, ou un double clic, lance le chapitre choisi ; Tab passe au stand d'exercice, et revient.

![Les chapitres](assets/chapitres.png)

### Prologue : l'arrivée

Lina vient de monter avec le convoi de *Pierres Claires*. Bilal, le fils du meunier, l'emmène sur une butte au-dessus de Darra-ye Sang, à 2 200 m. Pas d'arme : des jumelles 8×30, au champ de 7°, dont l'échelle compte en millièmes (un millième : un mètre vu à mille mètres). On ne tire pas. Il faut repérer le village et l'homme qui guette près du pick-up des Hommes du Col, en les gardant deux secondes dans les jumelles, et estimer trois distances : celle du camion de l'ONG (3,3 m de haut, à 420 m), du pick-up (1,85 m, à 650 m) et de la maison du meunier (6 m jusqu'au toit, à 900 m). La règle : la taille en mètres, fois mille, divisée par les millièmes lus dans l'échelle. L'échelle verticale, au milieu, se pose sur la base de l'objet ; les jumelles sur l'objet, on choisit parmi trois distances avec 1, 2 ou 3. Une mauvaise réponse ne fait pas échouer : Lina redit la taille, et l'on mesure à nouveau. Au-dessus des toits volent les cerfs-volants des enfants.

![Le camion de Pierres Claires dans les jumelles, l'échelle en millièmes posée dessus](assets/prologue-jumelles.png)

### La route en lacets

Le chapitre 2 : à 2 600 m, au rebord d'une crête, au-dessus de la route en lacets qui descend vers la vallée. Les Hommes du Col ont barré le deuxième lacet avec des fûts, et le convoi de *Pierres Claires* attend plus bas. Au Dragounov et à la PSO-1, dix cartouches de 7N1, il faut mettre hors d'usage leur matériel sans toucher personne : le moteur du pick-up (323 m), la radio (450 m), sous son abri de bâche bleue, et le générateur (515 m), devant la tente, de 21° à 18° sous l'horizon. Toucher un des deux hommes du barrage, ou un camion du convoi, fait échouer la mission. Le matériel touché fume. Le vent remonte la vallée ; les cerfs-volants de Bilal, au bout de leur ficelle, le montent : plus il souffle, plus ils se couchent.

Le pick-up, la radio, le générateur, les fûts, les camions, les hommes, l'abri et la tente, comme le panneau solaire, la parabole et le relais du chapitre 3 et les projecteurs du chapitre 4 et la mitrailleuse du chapitre 5, et l'Écho couché derrière son fusil et ses sacs au chapitre 6, et ce fusil brisé à l'épilogue, sont des modèles de `blender/col.py`. Pour la balle, chacun est une boîte tournée comme lui ; la partie à toucher (le moteur sous le capot, le poste de radio, le groupe) est un disque invisible posé là où la ligne de visée entre dans l'objet.

![La radio, sous son abri de bâche bleue, dans la PSO-1](assets/chapitre2-lunette.png)

### L'air mince

Le chapitre 3 : à 3 000 m, −3 °C, au fond d'un cirque enneigé sous le col. Sur la pente d'en face, les Hommes du Col ont monté le relais par lequel le Collecteur parle à ses hommes : un panneau solaire (501 m), une parabole (599 m) et le boîtier radio sur son mât en treillis (688 m), de 23° à 28° au-dessus de l'horizon. Un homme le garde : le toucher fait échouer la mission. Grigori garde sa SVD ; Lina tire avec sa .308, dix cartouches.

Ici, la touche R ne donne plus le réglage exact, mais la **table de Lina**, calculée au niveau de la mer (15 °C, air sec) et pour un tir à plat. À 3 000 m, l'air (0,90 kg/m³ au lieu de 1,23) freine moins la balle, et vers le haut la pesanteur ne courbe que la part horizontale du trajet : la table fait tirer haut, de 44 cm sur le panneau à 1,30 m sur le relais. Grigori le dit au premier coup passé au-dessus ; la correction d'après l'impact (T) ramène la balle. Au premier objectif atteint, Grigori est touché au bras par un tireur que personne n'a entendu.

![Le boîtier du relais, sur son mât, dans la lunette à 25×](assets/chapitre3-lunette.png)

### Nuit sans lune

Le chapitre 4 : une nuit sans lune à 2 200 m, 2 °C. Les Hommes du Col retiennent quatre démineurs de *Pierres Claires* dans une tente, au fond d'un camp, au creux de la vallée. Depuis une butte, à la VSS (9×39 subsonique, PSO-1-1), il faut éteindre les deux projecteurs (173 et 248 m) et faire taire la radio posée près du feu (214 m) ; dans le noir, les démineurs sortent par derrière. Toucher un garde ou la tente fait échouer la mission, comme une balle qui tombe à moins de 4,5 m du feu : les gardes l'entendraient. La balle, lente (290 m/s), tombe de près de 2 m à 200 m : il faut régler le tambour juste, et Grigori dit si le coup est passé dessous ou dessus.

La nuit, le jeu dessine un ciel étoilé, avec la Voie lactée, et n'éclaire plus le paysage que par les étoiles. Les lampes éclairent autour d'elles, jusqu'à quatre à la fois : le projecteur dans son faisceau, le feu qui vacille, la lanterne posée près de la radio. Le shader du brouillard retrouve la position de chaque fragment dans le monde et y ajoute leur lumière. Un projecteur touché à la lampe s'éteint ; touché au mât, il reste allumé.

![La radio, à côté du feu des gardes, dans la PSO-1-1](assets/chapitre4-lunette.png)

### Vallée contre vallée

Le chapitre 5 : un après-midi chaud, à 1 900 m, 24 °C. Lina tire d'un versant à l'autre, au-dessus du fond où coule la rivière de la centrale, 230 m plus bas. En face, les Hommes du Col ont monté une mitrailleuse lourde (1 240 m), avec leur générateur (1 330 m) et leur pick-up (1 426 m). À la .338 Lapua Magnum, balle de 300 grains, dix cartouches. Toucher un homme fait échouer la mission ; au premier objectif atteint, Grigori reconnaît celui qui les regarde depuis la crête.

Le vent change le long de la ligne de tir : sur notre versant, 3 m/s de la gauche ; au fond, 6 m/s de la droite, qui remonte la rivière à contre-sens ; en face, 2,5 m/s de la gauche. Chaque zone a ses rafales, décalées, et ses drapeaux ; la balle, en vol pendant plus de deux secondes, traverse les trois. Le conseil (R) ne connaît que le vent du poste : il fait manquer de 2 à 2,7 m sur le côté. Restent les drapeaux de chaque zone, le mirage de la chaleur, qui ondule avec le vent de là où l'on regarde, et la correction d'après l'impact (T).

![La mitrailleuse, à 1 240 m, dans la lunette à 25×](assets/chapitre5-lunette.png)

### L'Écho

Le chapitre 6 : le col, à 3 400 m, −8 °C, sous la neige. D'une épaule du col à l'autre, à 780 m, par-dessus l'ensellement où le vent s'engouffre. En face, Youssef est couché derrière son fusil, posé sur des sacs de sable, sa radio à côté. À la .338 Lapua Magnum, huit cartouches. Trois vents : 4 m/s de la droite sur notre épaule ; 8,5 m/s dans le couloir, en fortes rafales ; 3,5 m/s sur la sienne, à l'abri.

D'abord le repérer : sa lunette renvoie le soleil, un éclat bref toutes les sept secondes. Il faut garder le réticule sur lui, dans la lunette, deux secondes. Puis faire taire la radio. Après le premier coup, et après le troisième, l'Écho répond : une balle dans le sac, à un mètre de Lina, et jamais de détonation. Le dernier objectif est un choix : briser son fusil en visant la cloche de sa lunette, un disque de 8 cm à 46 cm du sol, ou baisser le sien (B). Les deux fins réussissent la mission ; le carnet retient laquelle. Toucher Youssef la fait échouer. Couché, il ne dépasse pas 40 cm : une balle qui manque le fusil de côté passe au-dessus de lui.

![Le fusil de l'Écho, sur ses sacs, à 779 m, dans la lunette à 25×](assets/chapitre6-lunette.png)

### Épilogue : le col

Le lendemain, la neige tombe sur le col, −4 °C, presque sans vent. Le convoi de *Pierres Claires* s'est arrêté dans l'ensellement, à 360 m, pour mettre les chaînes ; après lui, le col fermera jusqu'au printemps. On ne tire plus : le premier coup fait échouer l'épilogue. Il faut regarder, dans la lunette, deux secondes chaque fois : le premier camion, l'autre épaule, le dernier camion. L'autre épaule dépend de la fin du chapitre 6, que le carnet a retenue : Youssef debout près de ses sacs, si Lina a baissé son fusil ; ses sacs et son fusil brisé, laissés là, si elle a tiré. Grigori le dit autrement dans chaque cas.

![Épilogue : Youssef debout sur l'autre épaule, sous la neige, à 25×](assets/epilogue-baisse.png)

### L'écran de choix

Chaque choix affiche la cartouche dessinée à l'échelle (la même pour toutes), ses caractéristiques et son histoire, et le réticule de la lunette tel qu'on le voit au grossissement maximal, avec son histoire. Toutes les associations sont permises : une lunette à tambour gradué pour une autre munition ne tombe plus juste, et c'est au tireur de compenser.

Les conditions se règlent sous les fiches, avec les boutons − et + (maintenus, ils défilent) ou à la molette : altitude, température, humidité, vent moyen, provenance du vent (façon horloge, par rapport à la ligne de tir), force des rafales, sol enneigé et pluie. Six préréglages servent de point de départ : Darra-ye Sang en automne, le niveau de la mer sans vent, le col en hiver, une plaine en été, une tempête de neige et une averse de printemps. La densité de l'air qui en résulte s'affiche en direct : c'est elle qui fait varier la chute de la balle. L'arme reste réglée au niveau de la mer : au niveau de la mer, le tambour de la PSO-1 tombe juste ; à 2 200 m, la balle passe au-dessus de la plaque de 1 000 m ; par grand froid, elle tombe plus bas que par temps chaud.

La pluie (bruine, pluie ou averse) sature l'air (humidité de 100 %) et réduit la visibilité à 4 000, 1 500 ou 600 m : un brouillard calculé selon la distance efface le fond de la vallée, puis les plaques lointaines. La lumière baisse, la pluie tombe inclinée par le vent, des gouttes coulent sur l'objectif de la lunette, la balle soulève de la boue au lieu de la poussière, et le bruit de la pluie couvre en partie le gong lointain. Les gouttes ne dévient pas la balle de façon mesurable : le jeu n'en tient pas compte.

![Une averse dans la lunette tactique : la plaque de 800 m se perd dans le gris](assets/exercice-averse-lunette.png)

![Le choix de l'arme et de la lunette](assets/exercice-choix.png)

Le stand compte dix plaques en acier, de 100 à 1 000 m, peintes comme sur un vrai stand pour trancher sur le fond : face blanche cerclée de noir, orange vif sur la neige, avec une peinture qui perce un peu mieux la brume que le décor. Elles sont de plus en plus grandes, tour à tour à gauche et à droite, et de plus en plus écartées de l'axe : vue du tireur, aucune ne se cache derrière une plus proche. Ici, la .308 et la lunette tactique à 12× : 48 clics de hausse (4,8 mrad) pour la plaque de 600 m. Le carnet note l'écart de chaque balle, même manquée, dans le plan de la cible visée.

![La plaque de 600 m dans la lunette tactique](assets/exercice-lunette-600m.png)

Avec la caméra qui suit la balle, on voit la balle du calibre choisi en vraie grandeur, de trois quarts arrière : le profil de l'écran de choix (ogive tangente, culot en dépouille pour les balles de fusil, plomb nu pour la .22 LR) tourné autour de son axe, avec les empreintes des rayures du canon. Le ralenti s'adapte à la distance : le vol dure environ trois secondes, que la plaque soit à 100 ou à 1 000 m. À l'impact, la caméra recule pour montrer la plaque. Pendant le vol puis sur l'impact, la souris fait tourner la caméra autour de la balle et la molette règle le recul ; tant qu'on bouge la caméra, la vue de l'impact reste.

![La balle de .308 en vol vers la plaque de 600 m](assets/exercice-camera-balle.png)

### Le stand du vieil homme

Le chapitre 1 : une vallée à 2 200 m d'altitude, la table de tir de Grigori et trois plaques en acier suspendues à 50, 100 et 150 m, à la TOZ-8. Des drapeaux montrent le vent, qui forcit et tourne par rafales. Le son du gong revient avec le retard dû à la distance.

C'est une mission : « La leçon du vieil homme ». Grigori la présente d'abord, réplique par réplique (Entrée pour passer à la suivante). Il faut ensuite toucher les trois plaques avec dix cartouches de .22 LR. Les objectifs et les cartouches restantes s'affichent en haut à droite. Grigori commente les coups en sous-titre : un manqué, chaque plaque touchée, la dernière cartouche. Quand la mission se termine, réussie ou faute de cartouches, un écran le dit et le résultat est noté dans le carnet ; Entrée la recommence.

![Le stand, vue du tireur après un tir sur la plaque de 50 m](assets/stand-vue.png)

Dans la lunette de la TOZ-8 : le chevron, l'échelle de dérive en millièmes et la courbe de distance que Grigori a barrée d'un trait d'encre. La visée tremble avec la respiration.

![Vue dans la lunette de la TOZ-8](assets/stand-lunette.png)

### Prérequis

Le rendu utilise [raylib-go](https://github.com/gen2brain/raylib-go), qui se compile avec cgo. Sous Debian ou Ubuntu :

```
sudo apt install gcc libgl1-mesa-dev libegl-dev libx11-dev libxrandr-dev libxinerama-dev \
  libxcursor-dev libxi-dev libdrm-dev libgbm-dev libwayland-dev libxkbcommon-dev
```

La même fenêtre fonctionne sous Wayland et sous X11. Sans ces en-têtes, `go build -tags glfw ./cmd/volkov` utilise l'ancien backend GLFW, qui n'a pas besoin de `libdrm-dev` ni de `libgbm-dev`.

### L'icône

L'icône du jeu, la couverture du carnet et la vue d'une lunette, est embarquée dans le programme (`internal/rendu/icone.png`, dessinée par `go run ./cmd/icone`) : la fenêtre la porte sous X11 et sous Windows, et sous Wayland quand le bureau accepte les icônes de fenêtre. `make installer` compile le jeu et l'ajoute au menu des applications (`~/.local/share/applications/volkov.desktop`), ce qui donne aussi l'icône dans la barre des tâches de GNOME sous Wayland. Avec le backend GLFW (`-tags glfw`), qui ne sait pas poser d'icône sous Wayland, la fenêtre passe par XWayland ; `-wayland` la garde en Wayland natif, sans icône.

### Les versions publiées

Chaque version est publiée sur GitHub, dans les *Releases* : une archive pour Linux (`volkov_X.Y.Z_linux_amd64.tar.gz`, avec l'icône et le fichier `.desktop`), un paquet Debian et Ubuntu (`volkov_X.Y.Z_amd64.deb`), une archive pour Windows (`volkov_X.Y.Z_windows_amd64.zip`) et leurs sommes de contrôle. Le jeu tient en un seul fichier : tout y est embarqué. `volkov -version` affiche sa version.

```
sudo apt install ./volkov_X.Y.Z_amd64.deb           # Debian, Ubuntu : le jeu apparaît dans le menu
```

Pour publier : `git flow release start X.Y.Z`, puis `git flow release finish X.Y.Z`, qui pose le tag `vX.Y.Z`, et `git push origin main develop --tags`. Le workflow `.github/workflows/release.yml` lance alors GoReleaser (`.goreleaser.yaml`) : Linux est compilé sur place, Windows avec mingw-w64, raylib demandant cgo. La CI compile aussi le jeu pour Windows à chaque push. `make instantane` essaie GoReleaser sur la machine, sans rien publier.

## Ce qui existe déjà

- **`internal/balistique`** : moteur balistique testé.
  - Traînée aérodynamique selon le modèle G1, avec un coefficient balistique propre à chaque munition.
  - Densité de l'air calculée à partir de l'altitude, de la température, de l'humidité et de la pression.
  - Vent par zones le long du trajet, avec la provenance indiquée façon horloge (3 h = de la droite).
  - Tirs inclinés vers le haut ou vers le bas.
  - Zéro de l'arme réglé dans des conditions de référence.
  - Tourelles en mrad, en MOA ou en millièmes russes.
  - Tambour de hausse gradué en distances, comme la PSO-1 (repères 1 à 10).
  - Type `Balle` avancé pas à pas, que la caméra qui suit le projectile pourra utiliser directement.
  - Repère du monde pour le jeu (X = nord, Y = haut, Z = est), avec azimut, site et vent venant d'un cap.
  - `Balle.Voler` : avance d'une image en petits pas de 0,5 ms et s'arrête au premier obstacle touché.
  - `SimulerAvecZero` : l'angle de zéro est calculé une seule fois par arme et munition.
- **`internal/jeu`** : les missions (`mission.go`, `missions.go`).
  - Une mission a un briefing, des objectifs (des cibles à toucher), un nombre de cartouches et des cibles interdites, dont un seul impact la fait échouer : un civil, une maison.
  - Les personnages parlent selon les événements : premier coup, coup manqué, cible touchée, dernière cartouche, réussite, échec.
  - Une fois la mission finie, on ne tire plus.
- **`internal/monde`** : ce que la balle peut toucher, sans dépendance graphique.
  - Relief plat ou en grille d'altitudes interpolées, utilisé comme sol.
  - Plaques en acier rondes, avec la position de l'impact vue du tireur.
- **`data/calibres.json`** : 14 calibres et 23 munitions, avec leur histoire, intégrés au binaire.
- **`data/lunettes.json`** : 6 lunettes (PU, PSO-1, PSO-1-1, celle de la TOZ de Grigori, une lunette tactique en mrad, la Leupold M3A du M24), chargées par `internal/optiques` et converties en tourelles et tambours du moteur.
- **`docs/CALIBRES.md`** : fiche de chaque calibre, avec des tables de tir calculées au niveau de la mer et à 2 200 m.
- **`docs/LUNETTES.md`** : fiche de chaque lunette, avec les repères des tambours et leur écart en montagne.
- **Illustrations** : chaque calibre et chaque lunette a une image SVG dessinée par `internal/illustrations` à partir de ses données (profil de la cartouche à l'échelle, réticule vu dans la lunette), rangée dans le JSON (champ `image`, data URI base64) et dans `docs/images/`.
- **`docs/HISTOIRE.md`** : base de l'histoire, des personnages et des chapitres.
- **`internal/jeu`** : l'état et les règles d'une partie, sans rendu et testés : conditions (altitude, température, humidité, vent et rafales) et leurs préréglages, réglages de la lunette, tremblement et souffle, vent qui change, tir, impact, carnet de tir avec l'écart de chaque balle dans le plan de la cible visée.
- **`internal/rendu`** et **`cmd/volkov`** : le jeu en 3D avec raylib. Le relief dessiné est exactement celui que touche la balle : le maillage est construit à partir de la même grille, découpée en triangles de la même façon.

## Commandes

```
make help                                      # liste des tâches
make check                                     # formatage, go vet et tests (avant chaque commit)
make lint                                      # golangci-lint, dans son conteneur
make vuln                                      # vulnérabilités connues (govulncheck)
make doc                                       # régénère les images et les fiches après modification d'un JSON
go run ./cmd/table -liste                      # liste des calibres et munitions
go run ./cmd/table -calibre 762x54r -alt 2200 -temp 28 -hum 20 -vent 6 -heure 3 -site -15
go run ./cmd/sons -calibre 338lm -stand vallee -o coup.wav   # écouter une détonation, échos compris
go run ./cmd/vitrine -modele fusil-svd             # un modèle seul, de près, avec le shader du jeu
```

Seul le rendu a une dépendance externe, raylib-go ; tout le reste n'utilise que la bibliothèque standard de Go (govulncheck est un outil du module). `make captures` refait les captures d'écran de `assets/` : le jeu tire seul, enregistre l'image et se ferme.

La CI GitHub Actions vérifie le formatage, `go vet`, les tests avec le détecteur de courses, que les fiches de `docs/` sont à jour, les vulnérabilités et golangci-lint.

## Développement

Le dépôt suit git flow : `main` pour les versions, `develop` pour l'intégration, une branche par fonctionnalité.

```
git flow feature start <nom>
make check && make lint
git flow feature finish <nom>
git push origin develop
```

## Structure

```
data/                 données du jeu (JSON intégré au binaire)
internal/balistique/  physique du tir
internal/munitions/   chargement du catalogue
internal/monde/       relief et cibles que la balle peut toucher
internal/optiques/    chargement du catalogue des lunettes
internal/illustrations/ images SVG des cartouches et des réticules
internal/jeu/         état et règles d'une partie (sans rendu)
internal/rendu/       rendu 3D, sons et commandes, avec raylib
cmd/volkov/           le jeu
assets/               captures d'écran du README
cmd/table/            table de tir en ligne de commande
cmd/vitrine/          un modèle seul, de près, avec le shader du jeu
cmd/doc-calibres/     générateur de docs/CALIBRES.md
cmd/doc-lunettes/     générateur de docs/LUNETTES.md
cmd/images/           range les images dans les JSON et docs/images/
docs/                 histoire et fiches
```

## Prochaines étapes

1. **Des modèles plus réalistes** : fait, jusqu'au grain des matières. Pour aller plus loin, de vraies textures dépliées en UV, cuites dans Blender ; le grain calculé leur a été préféré, pour garder des modèles légers et un même style.

   Contraintes : au plus 65 535 sommets par modèle (raylib) ; la végétation et les rochers, dessinés par centaines, restent légers ; les boîtes sur lesquelles bute la balle gardent les dimensions des modèles (étendre aux objets des chapitres le test des immeubles) ; un même style pour tous. Les modèles viennent des scripts de `blender/` et de leurs sources dans `blender/sources/` ; les bibliothèques d'objets et les générateurs 3D payants restent écartés. Pour les vues sous plusieurs angles et les rendus depuis Blender piloté à distance (MCP for Blender), installer numpy dans le Python de Blender.
2. Plus tard : les munitions qui vieillissent ou ont pris l'humidité, et le mirage du canon chaud qui déplace l'image du point visé.

## Licence

Le Carnet de Volkov est publié sous la licence [PolyForm Noncommercial 1.0.0](LICENSE.md) : le code, les modèles et les textes peuvent être utilisés, étudiés, modifiés et partagés librement, à condition que ce ne soit pas dans un but commercial. Toute copie doit s'accompagner de la licence et de la mention de copyright placée en tête du fichier `LICENSE.md`. Pour un usage commercial, il faut l'accord de l'auteur.

### Crédits

Le modèle du Dragounov (`internal/rendu/modeles/fusil-svd.glb` et sa source `blender/sources/fusil-svd.blend`) est adapté de « [SVD (Dragunov sniper rifle)](https://sketchfab.com/3d-models/svd-dragunov-sniper-rifle-2ac78fb5a0eb40f5a02a5b0a9f566abf) » de [LeroyCake](https://sketchfab.com/leroycake), sous licence [CC BY 4.0](http://creativecommons.org/licenses/by/4.0/), et non sous la licence du jeu. Modifications : les couleurs de ses textures reportées sur les sommets, le maillage simplifié, la crosse et le garde-main en polymère noir repeints en bois lamellé, le métal assombri, le tout mis à l'échelle et placé pour le jeu (`blender/importer.py`, `make svd`).

Les hommes (`homme-1.glb`, `homme-2.glb`) sont adaptés de « [soldier in Urban camouflage from the 90s](https://sketchfab.com/3d-models/soldier-in-urban-camouflage-from-the-90s-843246e38f7641cb91985e8a35281677) » de [Marko1937](https://sketchfab.com/Marko1937), sous licence [CC BY 4.0](http://creativecommons.org/licenses/by/4.0/) ; le pick-up (`pickup-1.glb`), de « [Ukrainian M998 Humvee pickup](https://sketchfab.com/3d-models/ukrainian-m998-humvee-pickup-f4890c76df644017932502a0812fd32a) » de [42manako](https://sketchfab.com/42manako), sous licence [CC BY-NC 4.0](http://creativecommons.org/licenses/by-nc/4.0/). Modifications : les couleurs de leurs textures reportées sur les sommets, le maillage simplifié, mis à l'échelle et placés pour le jeu (`make importes`).
