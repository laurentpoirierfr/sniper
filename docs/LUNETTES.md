# Lunettes

> Fichier généré par `go run ./cmd/doc-lunettes > docs/LUNETTES.md` à partir de `data/lunettes.json`.
> Ne pas modifier à la main : modifier le JSON puis régénérer.

Valeurs indicatives pour le jeu, d'après les caractéristiques publiées des modèles réels ; les lunettes marquées « inventée » n'existent que dans le jeu. Unités de réglage : mrad, moa ou millieme (millième russe, 1/6000 de tour ≈ 1,047 mrad). Pour un tambour gradué en distances, les repères sont calculés par le moteur balistique pour la munition indiquée, au niveau de la mer.

## Vue d'ensemble

| Lunette | Origine | Année | Grossissement | Réticule | Hausse | Armes |
|---|---|---|---|---|---|---|
| [PU 3,5×](#pu) | russe | 1940 | 3.5× | pointe | tambour | Mosin-Nagant 91/30, SVT-40 |
| [PSO-1 4×24](#pso1) | russe | 1963 | 4× | chevrons | tambour | SVD Dragounov, SVDS, PKM (variante PSO-1M2) |
| [PSO-1-1 4×24](#pso1-1) | russe | 1987 | 4× | chevrons | tambour | VSS Vintorez, AS Val |
| [La lunette de la TOZ *(inventée)*](#toz-grigori) | russe | 1989 | 4× | chevrons | tambour | TOZ-8M |
| [Lunette tactique 5-25×56](#tactique-525) | occidental | 2015 | 5-25× (premier plan focal) | grille | tourelle | .308 de Lina, Accuracy International AXMC, Sako TRG-42 |
| [Leupold Ultra M3A 10×42](#m3a) | occidental | 1988 | 10× | mil-dot | tambour | Remington 700 / M24 |

<a id="pu"></a>

## PU 3,5×

*Origine : russe · 1940 · grossissement 3.5× · champ 4.5° · non éclairé · parallaxe réglée à 300 m*

<img src="images/lunette-pu.svg" alt="Réticule de la PU 3,5×" width="320">

Petite lunette courte et légère, à grossissement fixe. Le tambour du dessus est gradué en centaines de mètres, de 1 à 13.

**Histoire.** Conçue en 1940 pour le fusil semi-automatique SVT-40, la PU est montée à partir de 1942 sur le Mosin-Nagant 91/30, plus fiable dans le froid et la boue. Simple et bon marché, elle équipe la plupart des tireurs d'élite soviétiques de la Seconde Guerre mondiale. Elle reste en service jusqu'à l'arrivée du Dragounov et de la PSO-1 dans les années 1960.

**Dans le jeu.** Lunette des flash-backs : celle du vieux Mosin de l'instructeur de Grigori. Peu de grossissement, aucune graduation pour le vent : tout repose sur le jugement du tireur.

**Réticule** (pointe, graduations en millième). Une pointe verticale au centre, encadrée de deux barres horizontales. Aucune échelle : les corrections de vent se font au jugé, en décalant la visée.

**Hausse :** tambour gradué de 100 à 1300 m, calculé pour la 7,62×54R LPS ordinaire 9,6 g.  
**Dérive :** tourelle, 1 millième par clic (1.047 mrad), ± 10 millièmes (± 10.5 mrad, 10 clics).

**Armes :** Mosin-Nagant 91/30, SVT-40

Repères du tambour, calculés pour **7,62×54R LPS ordinaire 9,6 g** au niveau de la mer à 15 °C. Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.

| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |
|---|---|---|---|---|
| 1 | 100 m | 0.0 mrad | 0.0 mrad | 0 cm trop haut |
| 2 | 200 m | 0.6 mrad | 0.6 mrad | 1 cm trop haut |
| 3 | 300 m | 1.5 mrad | 1.4 mrad | 4 cm trop haut |
| 4 | 400 m | 2.6 mrad | 2.4 mrad | 11 cm trop haut |
| 5 | 500 m | 4.0 mrad | 3.5 mrad | 25 cm trop haut |
| 6 | 600 m | 5.5 mrad | 4.7 mrad | 49 cm trop haut |
| 7 | 700 m | 7.3 mrad | 6.1 mrad | 87 cm trop haut |
| 8 | 800 m | 9.5 mrad | 7.7 mrad | 147 cm trop haut |
| 9 | 900 m | 12.0 mrad | 9.4 mrad | 234 cm trop haut |
| 10 | 1000 m | 15.0 mrad | 11.4 mrad | 353 cm trop haut |
| 11 | 1100 m | 18.3 mrad | 13.7 mrad | 507 cm trop haut |
| 12 | 1200 m | 22.1 mrad | 16.3 mrad | 699 cm trop haut |
| 13 | 1300 m | 26.2 mrad | 19.1 mrad | 930 cm trop haut |

<a id="pso1"></a>

## PSO-1 4×24

*Origine : russe · 1963 · grossissement 4× · objectif 24 mm · champ 6° · réticule éclairé · parallaxe réglée à 300 m*

<img src="images/lunette-pso1.svg" alt="Réticule de la PSO-1 4×24" width="320">

Lunette à grossissement fixe, montée sur le côté gauche de l'arme. Le tambour de hausse est gradué de 1 à 10, en centaines de mètres. Le réticule est éclairé par une petite pile pour tirer au crépuscule.

**Histoire.** Elle est adoptée en même temps que le fusil SVD Dragounov, au début des années 1960, et reste depuis la lunette de référence de l'armée soviétique puis russe. Les premiers modèles ont un petit écran qui s'allume quand il reçoit un rayon infrarouge, pour repérer les projecteurs de vision nocturne de l'adversaire. Elle a été copiée ou imitée dans tous les pays qui utilisaient le Dragounov ou ses dérivés.

**Dans le jeu.** La lunette de Grigori, au cœur du jeu à partir du chapitre 2. Le tambour tombe juste au niveau de la mer avec la 7N1, mais pas en altitude ni avec une autre munition : il faut savoir de combien le corriger, et c'est ce que contient le carnet.

**Réticule** (chevrons, graduations en millième). Un chevron principal pour viser, trois petits chevrons en dessous pour 1 100, 1 200 et 1 300 m, une échelle horizontale graduée en millièmes pour le vent et les cibles mobiles, et en bas à gauche une courbe qui donne la distance d'un homme debout (1,70 m) de 200 à 1 000 m.

**Hausse :** tambour gradué de 100 à 1000 m, calculé pour la 7,62×54R 7N1 sniper 9,8 g.  
**Dérive :** tourelle, 0.5 millième par clic (0.524 mrad), ± 10 millièmes (± 10.5 mrad, 20 clics).

**Armes :** SVD Dragounov, SVDS, PKM (variante PSO-1M2)

Repères du tambour, calculés pour **7,62×54R 7N1 sniper 9,8 g** au niveau de la mer à 15 °C. Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.

| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |
|---|---|---|---|---|
| 1 | 100 m | 0.0 mrad | 0.0 mrad | 0 cm trop haut |
| 2 | 200 m | 0.6 mrad | 0.6 mrad | 1 cm trop haut |
| 3 | 300 m | 1.5 mrad | 1.4 mrad | 4 cm trop haut |
| 4 | 400 m | 2.6 mrad | 2.3 mrad | 10 cm trop haut |
| 5 | 500 m | 3.8 mrad | 3.4 mrad | 23 cm trop haut |
| 6 | 600 m | 5.3 mrad | 4.6 mrad | 44 cm trop haut |
| 7 | 700 m | 7.0 mrad | 5.9 mrad | 79 cm trop haut |
| 8 | 800 m | 9.1 mrad | 7.4 mrad | 133 cm trop haut |
| 9 | 900 m | 11.4 mrad | 9.1 mrad | 211 cm trop haut |
| 10 | 1000 m | 14.2 mrad | 11.0 mrad | 320 cm trop haut |

<a id="pso1-1"></a>

## PSO-1-1 4×24

*Origine : russe · 1987 · grossissement 4× · objectif 24 mm · champ 6° · réticule éclairé · parallaxe réglée à 300 m*

<img src="images/lunette-pso1-1.svg" alt="Réticule de la PSO-1-1 4×24" width="320">

Une PSO-1 dont le tambour de hausse est recalculé pour la balle lente de 9×39 mm : il va de 50 à 400 m, par pas de 50 m.

**Histoire.** Quand le fusil silencieux VSS Vintorez est adopté en 1987, il reçoit une PSO-1 adaptée à sa munition subsonique, dont la trajectoire est très courbe. Le reste de la lunette est inchangé, ce qui permet aux tireurs formés sur le Dragounov de l'utiliser sans nouvel apprentissage.

**Dans le jeu.** Chapitre 4, « Nuit sans lune ». Les repères du tambour sont très espacés : une erreur de 50 m sur la distance fait manquer la cible de plusieurs dizaines de centimètres.

**Réticule** (chevrons, graduations en millième). Le réticule de la PSO-1, avec la même échelle de vent en millièmes et la même courbe de distance.

**Hausse :** tambour gradué de 50 à 400 m, calculé pour la 9×39 mm SP-5 16 g.  
**Dérive :** tourelle, 0.5 millième par clic (0.524 mrad), ± 10 millièmes (± 10.5 mrad, 20 clics).

**Armes :** VSS Vintorez, AS Val

Repères du tambour, calculés pour **9×39 mm SP-5 16 g** au niveau de la mer à 15 °C. Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.

| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |
|---|---|---|---|---|
| 1 | 50 m | -2.6 mrad | -2.6 mrad | 0 cm trop haut |
| 2 | 100 m | 0.0 mrad | -0.1 mrad | 1 cm trop haut |
| 3 | 150 m | 3.1 mrad | 2.9 mrad | 3 cm trop haut |
| 4 | 200 m | 6.4 mrad | 6.1 mrad | 6 cm trop haut |
| 5 | 250 m | 9.8 mrad | 9.3 mrad | 12 cm trop haut |
| 6 | 300 m | 13.4 mrad | 12.7 mrad | 20 cm trop haut |
| 7 | 350 m | 17.1 mrad | 16.2 mrad | 32 cm trop haut |
| 8 | 400 m | 21.0 mrad | 19.8 mrad | 48 cm trop haut |

<a id="toz-grigori"></a>

## La lunette de la TOZ

*Origine : russe · 1989 · grossissement 4× · objectif 24 mm · champ 6° · non éclairé · parallaxe réglée à 50 m*

<img src="images/lunette-toz-grigori.svg" alt="Réticule de la La lunette de la TOZ" width="320">

Une PSO-1 réformée, à l'éclairage hors d'usage, montée par Grigori sur sa carabine TOZ-8 avec un rail fait à la main. Il a regravé le tambour pour la .22 LR : de 25 à 150 m, par pas de 25 m.

**Histoire.** Objet inventé pour le jeu. Grigori a récupéré la lunette sur un Dragounov endommagé, l'année qui a suivi son installation au village. Il a calculé les nouveaux repères du tambour en tirant pendant tout un été sur des plaques de tôle, et les résultats sont les premières pages de son carnet.

**Dans le jeu.** Chapitre 1 et mode entraînement. Les mêmes gestes que sur le Dragounov, mais avec une balle si lente et si légère que le vent se voit sur chaque tir.

**Réticule** (chevrons, graduations en millième). Le réticule d'une PSO-1, avec l'échelle de vent en millièmes. La courbe de distance est fausse pour un si petit calibre et Grigori l'a recouverte d'un trait d'encre.

**Hausse :** tambour gradué de 25 à 150 m, calculé pour la .22 Long Rifle Standard 40 gr.  
**Dérive :** tourelle, 0.5 millième par clic (0.524 mrad), ± 10 millièmes (± 10.5 mrad, 20 clics).

**Armes :** TOZ-8M

Repères du tambour, calculés pour **.22 Long Rifle Standard 40 gr** au niveau de la mer à 15 °C. Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.

| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |
|---|---|---|---|---|
| 1 | 25 m | -0.3 mrad | -0.3 mrad | 0 cm trop haut |
| 2 | 50 m | 0.0 mrad | -0.1 mrad | 0 cm trop haut |
| 3 | 75 m | 1.0 mrad | 0.9 mrad | 1 cm trop haut |
| 4 | 100 m | 2.3 mrad | 2.1 mrad | 2 cm trop haut |
| 5 | 125 m | 3.6 mrad | 3.3 mrad | 4 cm trop haut |
| 6 | 150 m | 5.1 mrad | 4.7 mrad | 6 cm trop haut |

<a id="tactique-525"></a>

## Lunette tactique 5-25×56

*Origine : occidental · 2015 · grossissement 5-25× (premier plan focal) · objectif 56 mm · champ 4° · réticule éclairé · parallaxe réglable de 10 m à l'infini*

<img src="images/lunette-tactique-525.svg" alt="Réticule de la Lunette tactique 5-25×56" width="320">

Lunette moderne de tir à longue distance, à fort grossissement variable. Tourelles en mrad, tour après tour, avec un arrêt au zéro.

**Histoire.** Ce type de lunette se généralise dans les armées occidentales à partir des années 2000. Les fabricants d'Europe et d'Amérique adoptent le mrad pour les tourelles comme pour le réticule, ce qui permet de corriger un tir manqué en lisant directement l'écart dans la lunette. Le premier plan focal devient la norme sur les armes militaires.

**Dans le jeu.** La lunette de Lina sur sa .308, puis sur la .338 Lapua. Tout se fait en mrad et rien n'est pré-calculé : Lina compte sur ses tables, et doit apprendre à s'en passer.

**Réticule** (grille, graduations en mrad). Une croisée fine graduée tous les 0,2 mrad, avec sous le centre une grille de points pour viser plus haut et à côté sans toucher aux tourelles. Le réticule est dans le premier plan focal : ses graduations restent justes à tous les grossissements.

**Hausse :** tourelle, 0.1 mrad par clic (0.100 mrad), ± 30 mrad (± 30.0 mrad, 300 clics).  
**Dérive :** tourelle, 0.1 mrad par clic (0.100 mrad), ± 12 mrad (± 12.0 mrad, 120 clics).

**Armes :** .308 de Lina, Accuracy International AXMC, Sako TRG-42

<a id="m3a"></a>

## Leupold Ultra M3A 10×42

*Origine : occidental · 1988 · grossissement 10× · objectif 42 mm · champ 2.1° · non éclairé · parallaxe réglée à 300 m*

<img src="images/lunette-m3a.svg" alt="Réticule de la Leupold Ultra M3A 10×42" width="320">

Lunette à fort grossissement fixe. La tourelle de hausse est gravée en distances, de 100 à 1 000 m, pour une seule munition : c'est le même principe que le tambour de la PSO-1.

**Histoire.** Elle équipe le système de tireur d'élite M24 de l'armée américaine, adopté en 1988. Sa tourelle de hausse est calculée pour la munition de précision M118 de 7,62×51 OTAN. La M24 et sa lunette servent en Irak et en Afghanistan jusqu'à leur remplacement par le M2010 au début des années 2010.

**Dans le jeu.** Trouvée avec un M24 dans un ancien poste abandonné. La même logique que la PSO-1 vue par l'autre camp : Lina et Grigori comparent leurs méthodes.

**Réticule** (mil-dot, graduations en mrad). Une croisée avec des points espacés de 1 mrad, pour estimer la distance d'une cible de taille connue et corriger le vent.

**Hausse :** tambour gradué de 100 à 1000 m, calculé pour la .308 Winchester / 7,62×51 OTAN 175 gr match longue distance.  
**Dérive :** tourelle, 1 MOA par clic (0.291 mrad), ± 30 MOA (± 8.7 mrad, 30 clics).

**Armes :** Remington 700 / M24

Repères du tambour, calculés pour **.308 Winchester / 7,62×51 OTAN 175 gr match longue distance** au niveau de la mer à 15 °C. Les deux dernières colonnes montrent le même repère à 2 200 m d'altitude et 25 °C : la balle passe au-dessus du point visé.

| Repère | Distance | Hausse du repère | Hausse juste à 2 200 m | Impact à 2 200 m |
|---|---|---|---|---|
| 1 | 100 m | 0.0 mrad | 0.0 mrad | 0 cm trop haut |
| 2 | 200 m | 0.7 mrad | 0.6 mrad | 1 cm trop haut |
| 3 | 300 m | 1.6 mrad | 1.5 mrad | 4 cm trop haut |
| 4 | 400 m | 2.7 mrad | 2.5 mrad | 9 cm trop haut |
| 5 | 500 m | 4.0 mrad | 3.6 mrad | 20 cm trop haut |
| 6 | 600 m | 5.4 mrad | 4.8 mrad | 37 cm trop haut |
| 7 | 700 m | 7.1 mrad | 6.1 mrad | 65 cm trop haut |
| 8 | 800 m | 8.9 mrad | 7.6 mrad | 108 cm trop haut |
| 9 | 900 m | 11.1 mrad | 9.2 mrad | 168 cm trop haut |
| 10 | 1000 m | 13.5 mrad | 10.9 mrad | 253 cm trop haut |

