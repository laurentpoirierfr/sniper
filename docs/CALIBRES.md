# Calibres et munitions

> Fichier généré par `go run ./cmd/doc-calibres > docs/CALIBRES.md` à partir de `data/calibres.json`.
> Ne pas modifier à la main : modifier le JSON puis régénérer.

Valeurs indicatives pour le jeu (ordres de grandeur de munitions du commerce). Masse en grammes, vitesse à la bouche en m/s, coefficient balistique G1 en lb/in².

Les tables de tir sont calculées par le moteur balistique du jeu (modèle de traînée G1), lunette à 5 cm au-dessus du canon, zéro réglé au niveau de la mer à 15 °C. La colonne « 2 200 m » montre la même munition en montagne afghane (25 °C, 20 % d'humidité) : l'air plus léger fait moins chuter la balle, et le réglage fait au niveau de la mer ne tombe plus juste.

## Vue d'ensemble

| Calibre | Origine | Munitions | Portée en jeu | Armes |
|---|---|---|---|---|
| [.22 Long Rifle](#22lr) | occidental | 3 | 150 m | TOZ-8M, CZ 457, Ruger 10/22 |
| [9×39 mm](#9x39) | russe | 1 | 300 m | VSS Vintorez, AS Val |
| [5,45×39 mm](#545x39) | russe | 1 | 400 m | AK-74, AKS-74U |
| [7,62×39 mm](#762x39) | russe | 1 | 400 m | AKM, SKS |
| [7,62×54R](#762x54r) | russe | 3 | 1000 m | SVD Dragounov, Mosin-Nagant 91/30, SV-98 |
| [12,7×108 mm](#127x108) | russe | 1 | 1800 m | OSV-96, KSVK |
| [.223 Remington / 5,56×45 OTAN](#223rem) | occidental | 2 | 600 m | M4 SPR, HK416 |
| [.243 Winchester](#243win) | occidental | 1 | 700 m | Tikka T3x, Remington 700 |
| [6,5 Creedmoor](#65cm) | occidental | 1 | 1100 m | Accuracy International AT-X, Tikka T3x TAC A1 |
| [.308 Winchester / 7,62×51 OTAN](#308win) | occidental | 4 | 1000 m | Remington 700 / M24, Accuracy International AW, Sako TRG-22 |
| [.30-06 Springfield](#3006) | occidental | 1 | 900 m | M1903 Springfield, Winchester 70 |
| [.300 Winchester Magnum](#300wm) | occidental | 1 | 1200 m | M2010, Sako TRG-42 |
| [.338 Lapua Magnum](#338lm) | occidental | 2 | 1500 m | Accuracy International AXMC, Sako TRG-42, SV-98M |
| [.50 BMG (12,7×99 OTAN)](#50bmg) | occidental | 1 | 2000 m | Barrett M82, McMillan TAC-50 |

<a id="22lr"></a>

## .22 Long Rifle

*Origine : occidental · diamètre de balle 5.70 mm · zéro 50 m · portée en jeu 150 m*

![Cartouche .22 Long Rifle à l'échelle](images/calibre-22lr.svg)

La plus petite et la plus ancienne cartouche de la liste (1887). Balle en plomb très légère, à peine plus rapide que le son. Silencieuse, sans recul, bon marché : c'est la cartouche d'apprentissage par excellence.

**Histoire.** Elle descend de la .22 Short de 1857, première cartouche métallique d'Amérique, créée pour le petit revolver Smith & Wesson n° 1. La Stevens Arms la rallonge en 1887 et donne naissance à la .22 Long Rifle, qui est encore aujourd'hui la cartouche la plus fabriquée au monde, à plusieurs milliards d'exemplaires par an. En URSS, la carabine TOZ-8 de l'usine de Toula (1932) a formé des générations de tireurs dans les clubs de tir de la DOSAAF, l'association de préparation militaire : beaucoup de tireurs d'élite soviétiques ont tiré leurs premières balles avec elle.

**Dans le jeu.** Arme d'entraînement de Grigori au chapitre 1. Chute énorme au-delà de 100 m et dérive spectaculaire au moindre vent : idéale pour apprendre à lire le vent de près.

**Armes :** TOZ-8M, CZ 457, Ruger 10/22

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| Standard 40 gr | 2.59 g | 330 m/s | 0.125 | 141 J | Juste au-dessus du son à la bouche, la repasse très vite. |
| Subsonique 40 gr | 2.59 g | 315 m/s | 0.125 | 128 J | Presque inaudible, stable car jamais transsonique. |
| Haute vitesse 36 gr | 2.33 g | 390 m/s | 0.110 | 177 J | Plus tendue de près, mais traverse le mur du son en vol. |

Table de tir, munition **Standard 40 gr** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 50 m | 298 m/s | 0.88 | 0 cm | 0.0 mrad | -0.1 mrad | 4 cm à gauche | 0.8 mrad à droite |
| 100 m | 276 m/s | 0.81 | -23 cm | 2.3 mrad | 2.1 mrad | 16 cm à gauche | 1.6 mrad à droite |
| 150 m | 258 m/s | 0.76 | -77 cm | 5.1 mrad | 4.7 mrad | 34 cm à gauche | 2.2 mrad à droite |

<a id="9x39"></a>

## 9×39 mm

*Origine : russe · diamètre de balle 9.25 mm · zéro 100 m · portée en jeu 300 m*

![Cartouche 9×39 mm à l'échelle](images/calibre-9x39.svg)

Cartouche soviétique subsonique conçue pour les armes silencieuses des forces spéciales. Balle lourde et lente qui garde son énergie à courte distance tout en restant discrète.

**Histoire.** Elle naît à la fin des années 1980 à l'institut TsNIITochMash de Klimovsk, près de Moscou. Les ingénieurs partent de l'étui de la 7,62×39 et l'élargissent pour recevoir une balle de 9 mm, lourde et lente, qui perce encore un gilet pare-balles à 400 m. Deux versions sont créées : la SP-5 pour la précision et la SP-6 à noyau perforant. Le fusil VSS Vintorez et le fusil d'assaut AS Val sont adoptés en 1987 par les unités spéciales du KGB et du ministère de l'Intérieur, puis employés en Tchétchénie.

**Dans le jeu.** Missions d'infiltration de nuit. Aucun claquement supersonique : les ennemis ne savent pas d'où vient le tir. Trajectoire en cloche, réglages de hausse importants dès 200 m.

**Armes :** VSS Vintorez, AS Val

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| SP-5 16 g | 16.20 g | 290 m/s | 0.300 | 681 J | Munition de précision. |

Table de tir, munition **SP-5 16 g** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 50 m | 281 m/s | 0.83 | 13 cm | -2.6 mrad | -2.6 mrad | 1 cm à gauche | 0.3 mrad à droite |
| 100 m | 273 m/s | 0.80 | 0 cm | 0.0 mrad | -0.1 mrad | 6 cm à gauche | 0.6 mrad à droite |
| 150 m | 265 m/s | 0.78 | -46 cm | 3.1 mrad | 2.9 mrad | 12 cm à gauche | 0.8 mrad à droite |
| 200 m | 258 m/s | 0.76 | -127 cm | 6.4 mrad | 6.1 mrad | 22 cm à gauche | 1.1 mrad à droite |
| 250 m | 251 m/s | 0.74 | -245 cm | 9.8 mrad | 9.3 mrad | 34 cm à gauche | 1.4 mrad à droite |
| 300 m | 245 m/s | 0.72 | -402 cm | 13.4 mrad | 12.7 mrad | 49 cm à gauche | 1.6 mrad à droite |

<a id="545x39"></a>

## 5,45×39 mm

*Origine : russe · diamètre de balle 5.60 mm · zéro 100 m · portée en jeu 400 m*

![Cartouche 5,45×39 mm à l'échelle](images/calibre-545x39.svg)

Cartouche d'infanterie soviétique des années 1970, très répandue en Afghanistan depuis la guerre de 1979-1989. Balle légère et rapide, trajectoire tendue jusqu'à 300 m.

**Histoire.** Adoptée en 1974 avec l'AK-74, elle répond à la 5,56 mm américaine apparue au Vietnam : une balle plus petite et plus rapide, qui permet de porter plus de munitions et de mieux tenir l'arme en rafale. La balle 7N6 a une cavité vide sous sa pointe, qui la fait basculer dans la cible. Les moudjahidines afghans, qui découvrent ses blessures pendant la guerre de 1979-1989, la surnomment la « balle empoisonnée ».

**Dans le jeu.** Arme de dépannage récupérée sur le terrain. Précise de près, vite emportée par le vent au-delà de 400 m.

**Armes :** AK-74, AKS-74U

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 7N6 3,4 g | 3.40 g | 880 m/s | 0.300 | 1316 J | Munition standard. |

Table de tir, munition **7N6 3,4 g** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 50 m | 828 m/s | 2.43 | -1 cm | 0.1 mrad | 0.1 mrad | 1 cm à gauche | 0.2 mrad à droite |
| 100 m | 777 m/s | 2.28 | 0 cm | 0.0 mrad | 0.0 mrad | 4 cm à gauche | 0.4 mrad à droite |
| 150 m | 728 m/s | 2.14 | -3 cm | 0.2 mrad | 0.2 mrad | 8 cm à gauche | 0.6 mrad à droite |
| 200 m | 681 m/s | 2.00 | -11 cm | 0.6 mrad | 0.5 mrad | 16 cm à gauche | 0.8 mrad à droite |
| 250 m | 636 m/s | 1.87 | -25 cm | 1.0 mrad | 0.9 mrad | 25 cm à gauche | 1.0 mrad à droite |
| 300 m | 593 m/s | 1.74 | -44 cm | 1.5 mrad | 1.3 mrad | 37 cm à gauche | 1.2 mrad à droite |
| 350 m | 551 m/s | 1.62 | -70 cm | 2.0 mrad | 1.7 mrad | 53 cm à gauche | 1.5 mrad à droite |
| 400 m | 512 m/s | 1.50 | -105 cm | 2.6 mrad | 2.2 mrad | 71 cm à gauche | 1.8 mrad à droite |

<a id="762x39"></a>

## 7,62×39 mm

*Origine : russe · diamètre de balle 7.92 mm · zéro 100 m · portée en jeu 400 m*

![Cartouche 7,62×39 mm à l'échelle](images/calibre-762x39.svg)

La cartouche de la Kalachnikov AK-47, la plus répandue au monde. Robuste, mais lente et peu aérodynamique : sa trajectoire s'effondre au-delà de 300 m.

**Histoire.** Conçue en URSS en 1943, sous l'influence de la cartouche allemande 7,92×33 Kurz du fusil d'assaut StG 44, elle est d'abord utilisée par la carabine SKS en 1945. Mikhaïl Kalachnikov l'adopte pour l'AK-47 en 1949. Avec plus de cent millions d'armes de la famille Kalachnikov fabriquées, c'est la cartouche militaire la plus répandue de l'histoire. Les arsenaux soviétiques, chinois et est-européens en ont inondé l'Afghanistan, où elle se trouve encore dans chaque village.

**Dans le jeu.** Omniprésente chez les ennemis. Arme d'appoint pour le joueur, inadaptée au tir lointain : elle sert à montrer pourquoi on choisit un vrai calibre de précision.

**Armes :** AKM, SKS

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 57-N-231 8 g | 7.90 g | 715 m/s | 0.290 | 2019 J | Munition standard. |

Table de tir, munition **57-N-231 8 g** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 50 m | 667 m/s | 1.96 | 0 cm | -0.1 mrad | -0.1 mrad | 1 cm à gauche | 0.2 mrad à droite |
| 100 m | 621 m/s | 1.82 | 0 cm | 0.0 mrad | 0.0 mrad | 5 cm à gauche | 0.5 mrad à droite |
| 150 m | 577 m/s | 1.69 | -7 cm | 0.4 mrad | 0.4 mrad | 12 cm à gauche | 0.8 mrad à droite |
| 200 m | 534 m/s | 1.57 | -21 cm | 1.0 mrad | 0.9 mrad | 22 cm à gauche | 1.1 mrad à droite |
| 250 m | 495 m/s | 1.45 | -43 cm | 1.7 mrad | 1.5 mrad | 36 cm à gauche | 1.4 mrad à droite |
| 300 m | 457 m/s | 1.34 | -76 cm | 2.5 mrad | 2.2 mrad | 53 cm à gauche | 1.8 mrad à droite |
| 350 m | 423 m/s | 1.24 | -120 cm | 3.4 mrad | 3.0 mrad | 75 cm à gauche | 2.1 mrad à droite |
| 400 m | 393 m/s | 1.15 | -179 cm | 4.5 mrad | 3.8 mrad | 102 cm à gauche | 2.5 mrad à droite |

<a id="762x54r"></a>

## 7,62×54R

*Origine : russe · diamètre de balle 7.92 mm · zéro 100 m · portée en jeu 1000 m*

![Cartouche 7,62×54R à l'échelle](images/calibre-762x54r.svg)

Cartouche à bourrelet de 1891, toujours en service. C'est le calibre du Mosin-Nagant et du Dragounov. Le R signifie « rimmed » : le culot a un bourrelet qui dépasse.

**Histoire.** Adoptée en 1891 avec le fusil Mosin-Nagant, elle reçoit en 1908 une balle pointue qui la rend bien plus tendue. Elle traverse ensuite toutes les guerres russes et soviétiques. Pendant la Seconde Guerre mondiale, c'est la cartouche des tireurs d'élite soviétiques comme Vassili Zaïtsev à Stalingrad ou Lioudmila Pavlitchenko à Odessa et Sébastopol. En 1963, l'Armée rouge adopte le fusil semi-automatique SVD d'Evgueni Dragounov, puis, à la fin des années 1960, la munition de précision 7N1 qui lui est destinée. Plus de cent trente ans après sa création, elle reste en service, ce qui en fait l'une des plus anciennes cartouches militaires encore utilisées.

**Dans le jeu.** Calibre principal de l'histoire. Le Dragounov de Grigori, avec sa lunette PSO-1, l'utilise. Le cadran de hausse de la PSO-1 est gradué pour cette cartouche (1 à 10, en centaines de mètres).

**Armes :** SVD Dragounov, Mosin-Nagant 91/30, SV-98

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 7N1 sniper 9,8 g | 9.80 g | 830 m/s | 0.420 | 3376 J | Munition de précision d'origine du Dragounov. |
| LPS ordinaire 9,6 g | 9.60 g | 828 m/s | 0.400 | 3291 J | Munition de mitrailleuse, groupements plus larges. |
| 7N14 9,8 g | 9.80 g | 820 m/s | 0.420 | 3295 J | Version moderne de la 7N1. |

Table de tir, munition **7N1 sniper 9,8 g** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 758 m/s | 2.23 | 0 cm | 0.0 mrad | 0.0 mrad | 3 cm à gauche | 0.3 mrad à droite |
| 200 m | 690 m/s | 2.03 | -12 cm | 0.6 mrad | 0.6 mrad | 12 cm à gauche | 0.6 mrad à droite |
| 300 m | 626 m/s | 1.84 | -45 cm | 1.5 mrad | 1.4 mrad | 28 cm à gauche | 0.9 mrad à droite |
| 400 m | 565 m/s | 1.66 | -103 cm | 2.6 mrad | 2.3 mrad | 51 cm à gauche | 1.3 mrad à droite |
| 500 m | 508 m/s | 1.49 | -192 cm | 3.8 mrad | 3.4 mrad | 84 cm à gauche | 1.7 mrad à droite |
| 600 m | 456 m/s | 1.34 | -319 cm | 5.3 mrad | 4.6 mrad | 128 cm à gauche | 2.1 mrad à droite |
| 700 m | 410 m/s | 1.21 | -493 cm | 7.0 mrad | 5.9 mrad | 184 cm à gauche | 2.6 mrad à droite |
| 800 m | 371 m/s | 1.09 | -725 cm | 9.1 mrad | 7.4 mrad | 252 cm à gauche | 3.1 mrad à droite |
| 900 m | 340 m/s | 1.00 | -1029 cm | 11.4 mrad | 9.1 mrad | 332 cm à gauche | 3.7 mrad à droite |
| 1000 m | 317 m/s | 0.93 | -1418 cm | 14.2 mrad | 11.0 mrad | 425 cm à gauche | 4.2 mrad à droite |

<a id="127x108"></a>

## 12,7×108 mm

*Origine : russe · diamètre de balle 12.98 mm · zéro 300 m · portée en jeu 1800 m*

![Cartouche 12,7×108 mm à l'échelle](images/calibre-127x108.svg)

L'équivalent soviétique de la .50 BMG, conçu pour les mitrailleuses lourdes. Repris par les fusils antimatériel russes. Énorme masse, énorme énergie.

**Histoire.** Mise au point au début des années 1930 pour les mitrailleuses lourdes soviétiques, elle équipe à partir de 1938 la DChK, que les soldats surnomment « Douchka » (la « chérie »). En Afghanistan, les moudjahidines utilisent la Douchka comme arme antiaérienne contre les hélicoptères soviétiques, et beaucoup de crêtes de la région gardent encore des emplacements de tir. Dans les années 1990, la Russie la reprend pour ses premiers fusils antimatériel, l'OSV-96 puis le KSVK.

**Dans le jeu.** Fusil antimatériel du dernier acte : neutraliser des véhicules, des générateurs, ou un tireur abrité derrière un muret. Recul violent et nuage de poussière qui trahit la position.

**Armes :** OSV-96, KSVK

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| B-32 48 g | 48.30 g | 820 m/s | 0.700 | 16238 J | Munition standard. |

Table de tir, munition **B-32 48 g** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 200 m | 735 m/s | 2.16 | 16 cm | -0.8 mrad | -0.8 mrad | 7 cm à gauche | 0.3 mrad à droite |
| 400 m | 655 m/s | 1.93 | -36 cm | 0.9 mrad | 0.8 mrad | 29 cm à gauche | 0.7 mrad à droite |
| 600 m | 581 m/s | 1.71 | -180 cm | 3.0 mrad | 2.7 mrad | 69 cm à gauche | 1.2 mrad à droite |
| 800 m | 512 m/s | 1.50 | -441 cm | 5.5 mrad | 4.8 mrad | 131 cm à gauche | 1.6 mrad à droite |
| 1000 m | 450 m/s | 1.32 | -853 cm | 8.5 mrad | 7.3 mrad | 218 cm à gauche | 2.2 mrad à droite |
| 1200 m | 396 m/s | 1.16 | -1460 cm | 12.2 mrad | 10.1 mrad | 333 cm à gauche | 2.8 mrad à droite |
| 1400 m | 354 m/s | 1.04 | -2318 cm | 16.6 mrad | 13.3 mrad | 479 cm à gauche | 3.4 mrad à droite |
| 1600 m | 323 m/s | 0.95 | -3490 cm | 21.8 mrad | 16.9 mrad | 654 cm à gauche | 4.1 mrad à droite |
| 1800 m | 301 m/s | 0.89 | -5038 cm | 28.0 mrad | 21.2 mrad | 854 cm à gauche | 4.7 mrad à droite |

<a id="223rem"></a>

## .223 Remington / 5,56×45 OTAN

*Origine : occidental · diamètre de balle 5.70 mm · zéro 100 m · portée en jeu 600 m*

![Cartouche .223 Remington / 5,56×45 OTAN à l'échelle](images/calibre-223rem.svg)

Cartouche d'infanterie de l'OTAN. Avec des balles lourdes de type match, elle devient étonnamment précise jusqu'à 600 m.

**Histoire.** La .223 Remington est créée à la fin des années 1950 à partir de la .222 Remington, une cartouche de tir aux nuisibles, pour le fusil AR-15 d'Eugene Stoner. L'armée américaine l'adopte en 1964 avec le M16 pendant la guerre du Vietnam. L'OTAN en fait sa cartouche standard en 1980 sous le nom de 5,56×45 OTAN, avec la balle belge SS109, dont la M855 américaine est la version. Pendant la guerre en Afghanistan, les forces spéciales américaines tirent avec leurs fusils de précision légers Mk 12 SPR une balle lourde de 77 grains, la Mk 262, pour porter plus loin dans les vallées.

**Dans le jeu.** Fusil de précision léger, recul faible, idéal pour enchaîner les tirs. Sensible au vent en altitude.

**Armes :** M4 SPR, HK416

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 62 gr M855 | 4.00 g | 920 m/s | 0.300 | 1693 J | Munition standard. |
| 77 gr match | 4.99 g | 840 m/s | 0.370 | 1760 J | Meilleure au-delà de 400 m. |

Table de tir, munition **62 gr M855** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 814 m/s | 2.39 | 0 cm | 0.0 mrad | 0.0 mrad | 3 cm à gauche | 0.3 mrad à droite |
| 200 m | 716 m/s | 2.10 | -10 cm | 0.5 mrad | 0.4 mrad | 15 cm à gauche | 0.7 mrad à droite |
| 300 m | 625 m/s | 1.84 | -39 cm | 1.3 mrad | 1.1 mrad | 35 cm à gauche | 1.2 mrad à droite |
| 400 m | 541 m/s | 1.59 | -94 cm | 2.3 mrad | 2.0 mrad | 67 cm à gauche | 1.7 mrad à droite |
| 500 m | 465 m/s | 1.37 | -182 cm | 3.6 mrad | 3.0 mrad | 112 cm à gauche | 2.2 mrad à droite |
| 600 m | 401 m/s | 1.18 | -316 cm | 5.3 mrad | 4.2 mrad | 174 cm à gauche | 2.9 mrad à droite |

<a id="243win"></a>

## .243 Winchester

*Origine : occidental · diamètre de balle 6.17 mm · zéro 100 m · portée en jeu 700 m*

![Cartouche .243 Winchester à l'échelle](images/calibre-243win.svg)

Cartouche de chasse rapide et précise, dérivée de la .308. Recul modéré, trajectoire très tendue.

**Histoire.** Winchester la lance en 1955 en resserrant le collet de la .308 pour recevoir une balle de 6 mm. Elle devient très vite l'une des cartouches de chasse préférées en Amérique du Nord et en Europe, parce qu'elle convient aussi bien aux petits animaux nuisibles qu'au chevreuil avec un recul faible.

**Dans le jeu.** Arme civile trouvée dans une maison de chasseur. Bonne option intermédiaire, peu de recul.

**Armes :** Tikka T3x, Remington 700

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 105 gr | 6.80 g | 900 m/s | 0.500 | 2754 J | Balle longue à bon BC. |

Table de tir, munition **105 gr** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 836 m/s | 2.46 | 0 cm | 0.0 mrad | 0.0 mrad | 2 cm à gauche | 0.2 mrad à droite |
| 200 m | 776 m/s | 2.28 | -9 cm | 0.5 mrad | 0.4 mrad | 9 cm à gauche | 0.4 mrad à droite |
| 300 m | 717 m/s | 2.11 | -34 cm | 1.1 mrad | 1.1 mrad | 20 cm à gauche | 0.7 mrad à droite |
| 400 m | 662 m/s | 1.94 | -79 cm | 2.0 mrad | 1.8 mrad | 37 cm à gauche | 0.9 mrad à droite |
| 500 m | 609 m/s | 1.79 | -146 cm | 2.9 mrad | 2.6 mrad | 60 cm à gauche | 1.2 mrad à droite |
| 600 m | 558 m/s | 1.64 | -239 cm | 4.0 mrad | 3.5 mrad | 91 cm à gauche | 1.5 mrad à droite |
| 700 m | 511 m/s | 1.50 | -364 cm | 5.2 mrad | 4.5 mrad | 129 cm à gauche | 1.8 mrad à droite |

<a id="65cm"></a>

## 6,5 Creedmoor

*Origine : occidental · diamètre de balle 6.71 mm · zéro 100 m · portée en jeu 1100 m*

![Cartouche 6,5 Creedmoor à l'échelle](images/calibre-65cm.svg)

Cartouche moderne (2007) conçue pour le tir sportif longue distance. Balles très aérodynamiques, peu de recul, excellente résistance au vent.

**Histoire.** Elle a été dessinée en 2007 par Dave Emary, ingénieur chez Hornady, et Dennis DeMille, champion de tir de l'entreprise Creedmoor Sports. Son nom rappelle le stand de Creedmoor, près de New York, où se disputaient dans les années 1870 les grands matchs de tir à longue distance entre Américains et Irlandais. D'abord réservée aux compétitions, elle s'impose ensuite à la chasse, puis les forces spéciales américaines l'adoptent à la fin des années 2010 pour leurs fusils de précision.

**Dans le jeu.** Le fusil « facile » : moins de dérive au vent que la .308 et plus de vitesse au-delà de 800 m.

**Armes :** Accuracy International AT-X, Tikka T3x TAC A1

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 140 gr match | 9.07 g | 825 m/s | 0.620 | 3087 J | Munition de compétition. |

Table de tir, munition **140 gr match** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 776 m/s | 2.28 | 0 cm | 0.0 mrad | 0.0 mrad | 2 cm à gauche | 0.2 mrad à droite |
| 200 m | 729 m/s | 2.14 | -11 cm | 0.6 mrad | 0.5 mrad | 8 cm à gauche | 0.4 mrad à droite |
| 300 m | 684 m/s | 2.01 | -41 cm | 1.4 mrad | 1.3 mrad | 18 cm à gauche | 0.6 mrad à droite |
| 400 m | 640 m/s | 1.88 | -92 cm | 2.3 mrad | 2.1 mrad | 33 cm à gauche | 0.8 mrad à droite |
| 500 m | 598 m/s | 1.76 | -167 cm | 3.3 mrad | 3.1 mrad | 53 cm à gauche | 1.1 mrad à droite |
| 600 m | 557 m/s | 1.64 | -269 cm | 4.5 mrad | 4.1 mrad | 79 cm à gauche | 1.3 mrad à droite |
| 700 m | 519 m/s | 1.52 | -403 cm | 5.8 mrad | 5.2 mrad | 112 cm à gauche | 1.6 mrad à droite |
| 800 m | 482 m/s | 1.42 | -574 cm | 7.2 mrad | 6.3 mrad | 151 cm à gauche | 1.9 mrad à droite |
| 900 m | 448 m/s | 1.32 | -786 cm | 8.7 mrad | 7.6 mrad | 198 cm à gauche | 2.2 mrad à droite |
| 1000 m | 417 m/s | 1.23 | -1048 cm | 10.5 mrad | 8.9 mrad | 253 cm à gauche | 2.5 mrad à droite |
| 1100 m | 389 m/s | 1.14 | -1366 cm | 12.4 mrad | 10.4 mrad | 317 cm à gauche | 2.9 mrad à droite |

<a id="308win"></a>

## .308 Winchester / 7,62×51 OTAN

*Origine : occidental · diamètre de balle 7.82 mm · zéro 100 m · portée en jeu 1000 m*

![Cartouche .308 Winchester / 7,62×51 OTAN à l'échelle](images/calibre-308win.svg)

La référence du tir de précision militaire et policier depuis les années 1960. Équilibre entre précision, puissance, recul et disponibilité. Elle repasse sous la vitesse du son vers 800 à 900 m.

**Histoire.** Elle vient d'une cartouche militaire américaine expérimentale, plus courte que la .30-06 mais presque aussi puissante. Winchester la commercialise en 1952 sous le nom de .308 Winchester, deux ans avant que l'OTAN n'adopte la version militaire, la 7,62×51 OTAN, en 1954. Elle équipe le M14 américain, le FN FAL belge et le G3 allemand, puis presque tous les fusils de précision occidentaux de la guerre froide, dont le M24 américain en 1988. Les tireurs d'élite français l'ont utilisée sur le FR F2.

**Dans le jeu.** Le fusil personnel de Lina. Quatre munitions au choix : chacune change la trajectoire et la table de réglages.

**Armes :** Remington 700 / M24, Accuracy International AW, Sako TRG-22

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 150 gr chasse | 9.72 g | 860 m/s | 0.400 | 3594 J | Très tendue de près, chute vite au-delà de 500 m. |
| 168 gr match | 10.89 g | 810 m/s | 0.462 | 3572 J | Polyvalente jusqu'à 800 m. |
| 175 gr match longue distance | 11.34 g | 790 m/s | 0.505 | 3539 J | La meilleure au-delà de 800 m (défaut). |
| 200 gr subsonique | 12.96 g | 320 m/s | 0.500 | 664 J | Silencieuse avec modérateur, 200 m maximum. |

Table de tir, munition **175 gr match longue distance** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 732 m/s | 2.15 | 0 cm | 0.0 mrad | 0.0 mrad | 2 cm à gauche | 0.2 mrad à droite |
| 200 m | 676 m/s | 1.99 | -13 cm | 0.7 mrad | 0.6 mrad | 10 cm à gauche | 0.5 mrad à droite |
| 300 m | 623 m/s | 1.83 | -48 cm | 1.6 mrad | 1.5 mrad | 24 cm à gauche | 0.8 mrad à droite |
| 400 m | 572 m/s | 1.68 | -108 cm | 2.7 mrad | 2.5 mrad | 45 cm à gauche | 1.1 mrad à droite |
| 500 m | 524 m/s | 1.54 | -199 cm | 4.0 mrad | 3.6 mrad | 73 cm à gauche | 1.5 mrad à droite |
| 600 m | 479 m/s | 1.41 | -325 cm | 5.4 mrad | 4.8 mrad | 109 cm à gauche | 1.8 mrad à droite |
| 700 m | 438 m/s | 1.29 | -494 cm | 7.1 mrad | 6.1 mrad | 155 cm à gauche | 2.2 mrad à droite |
| 800 m | 402 m/s | 1.18 | -714 cm | 8.9 mrad | 7.6 mrad | 211 cm à gauche | 2.6 mrad à droite |
| 900 m | 370 m/s | 1.09 | -995 cm | 11.1 mrad | 9.2 mrad | 277 cm à gauche | 3.1 mrad à droite |
| 1000 m | 344 m/s | 1.01 | -1347 cm | 13.5 mrad | 10.9 mrad | 355 cm à gauche | 3.5 mrad à droite |

<a id="3006"></a>

## .30-06 Springfield

*Origine : occidental · diamètre de balle 7.82 mm · zéro 100 m · portée en jeu 900 m*

![Cartouche .30-06 Springfield à l'échelle](images/calibre-3006.svg)

Cartouche militaire américaine de 1906, devenue un grand classique de la chasse. Un peu plus puissante que la .308 et plus longue.

**Histoire.** Adoptée par l'armée américaine en 1906, d'où le « 06 » de son nom, elle reçoit une balle pointue inspirée de la balle allemande de 1905. Elle sert pendant les deux guerres mondiales et la guerre de Corée, dans le fusil M1903 Springfield, le M1 Garand et le fusil-mitrailleur BAR. Au Vietnam, le tireur d'élite des Marines Carlos Hathcock l'utilise encore sur sa Winchester 70. Elle reste aujourd'hui l'une des grandes cartouches de chasse.

**Dans le jeu.** Vieux fusil à verrou trouvé chez un ancien. Fiable, recul marqué.

**Armes :** M1903 Springfield, Winchester 70

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 168 gr | 10.89 g | 820 m/s | 0.460 | 3661 J | Munition de précision. |

Table de tir, munition **168 gr** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 755 m/s | 2.22 | 0 cm | 0.0 mrad | 0.0 mrad | 3 cm à gauche | 0.3 mrad à droite |
| 200 m | 693 m/s | 2.04 | -12 cm | 0.6 mrad | 0.6 mrad | 11 cm à gauche | 0.5 mrad à droite |
| 300 m | 634 m/s | 1.86 | -45 cm | 1.5 mrad | 1.4 mrad | 25 cm à gauche | 0.8 mrad à droite |
| 400 m | 577 m/s | 1.70 | -102 cm | 2.6 mrad | 2.3 mrad | 47 cm à gauche | 1.2 mrad à droite |
| 500 m | 525 m/s | 1.54 | -189 cm | 3.8 mrad | 3.4 mrad | 77 cm à gauche | 1.5 mrad à droite |
| 600 m | 476 m/s | 1.40 | -312 cm | 5.2 mrad | 4.5 mrad | 116 cm à gauche | 1.9 mrad à droite |
| 700 m | 431 m/s | 1.27 | -478 cm | 6.8 mrad | 5.8 mrad | 166 cm à gauche | 2.4 mrad à droite |
| 800 m | 392 m/s | 1.15 | -697 cm | 8.7 mrad | 7.3 mrad | 226 cm à gauche | 2.8 mrad à droite |
| 900 m | 359 m/s | 1.06 | -980 cm | 10.9 mrad | 8.9 mrad | 299 cm à gauche | 3.3 mrad à droite |

<a id="300wm"></a>

## .300 Winchester Magnum

*Origine : occidental · diamètre de balle 7.82 mm · zéro 100 m · portée en jeu 1200 m*

![Cartouche .300 Winchester Magnum à l'échelle](images/calibre-300wm.svg)

Cartouche « magnum » : même diamètre que la .308, mais beaucoup plus de poudre. Elle reste supersonique bien au-delà de 1 000 m.

**Histoire.** Winchester la présente en 1963. Elle utilise un étui à ceinture, c'est-à-dire avec un bourrelet renforcé au-dessus du culot, dérivé de la .375 H&H Magnum, une cartouche anglaise de chasse en Afrique. D'abord cartouche de grand gibier, elle est adoptée par les tireurs d'élite des Navy SEALs, puis par l'armée américaine avec le M2010, une version modernisée du M24 qui sert en Afghanistan à partir de 2011.

**Dans le jeu.** Débloquée au chapitre 5 pour les tirs de vallée à vallée. Recul fort, usure du canon.

**Armes :** M2010, Sako TRG-42

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 190 gr | 12.31 g | 880 m/s | 0.533 | 4766 J | Munition de précision longue distance. |

Table de tir, munition **190 gr** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 100 m | 821 m/s | 2.41 | 0 cm | 0.0 mrad | 0.0 mrad | 2 cm à gauche | 0.2 mrad à droite |
| 200 m | 765 m/s | 2.25 | -10 cm | 0.5 mrad | 0.4 mrad | 8 cm à gauche | 0.4 mrad à droite |
| 300 m | 710 m/s | 2.09 | -36 cm | 1.2 mrad | 1.1 mrad | 19 cm à gauche | 0.6 mrad à droite |
| 400 m | 658 m/s | 1.93 | -82 cm | 2.0 mrad | 1.9 mrad | 36 cm à gauche | 0.9 mrad à droite |
| 500 m | 609 m/s | 1.79 | -150 cm | 3.0 mrad | 2.7 mrad | 58 cm à gauche | 1.2 mrad à droite |
| 600 m | 561 m/s | 1.65 | -245 cm | 4.1 mrad | 3.7 mrad | 87 cm à gauche | 1.4 mrad à droite |
| 700 m | 516 m/s | 1.52 | -372 cm | 5.3 mrad | 4.7 mrad | 123 cm à gauche | 1.8 mrad à droite |
| 800 m | 474 m/s | 1.39 | -535 cm | 6.7 mrad | 5.8 mrad | 167 cm à gauche | 2.1 mrad à droite |
| 900 m | 436 m/s | 1.28 | -742 cm | 8.2 mrad | 7.0 mrad | 220 cm à gauche | 2.4 mrad à droite |
| 1000 m | 401 m/s | 1.18 | -1000 cm | 10.0 mrad | 8.3 mrad | 283 cm à gauche | 2.8 mrad à droite |
| 1100 m | 371 m/s | 1.09 | -1320 cm | 12.0 mrad | 9.7 mrad | 356 cm à gauche | 3.2 mrad à droite |
| 1200 m | 346 m/s | 1.02 | -1711 cm | 14.3 mrad | 11.3 mrad | 439 cm à gauche | 3.7 mrad à droite |

<a id="338lm"></a>

## .338 Lapua Magnum

*Origine : occidental · diamètre de balle 8.61 mm · zéro 100 m · portée en jeu 1500 m*

![Cartouche .338 Lapua Magnum à l'échelle](images/calibre-338lm.svg)

Conçue dans les années 1980 pour le tir de précision au-delà de 1 000 m. Plus puissante que la .300 Win Mag tout en restant épaulable.

**Histoire.** Le projet démarre en 1983 aux États-Unis : l'armée cherche une cartouche capable de percer un gilet pare-balles à 1 000 m. C'est le fabricant finlandais Lapua qui la met au point à la fin des années 1980, à partir de l'étui de la .416 Rigby. En novembre 2009, dans la province du Helmand en Afghanistan, le caporal britannique Craig Harrison atteint deux combattants à 2 475 m avec une .338 Lapua. C'est alors le tir réussi le plus long jamais confirmé.

**Dans le jeu.** Arme reine du tir lointain en montagne. La balle de 300 gr est la plus stable au vent.

**Armes :** Accuracy International AXMC, Sako TRG-42, SV-98M

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 250 gr | 16.20 g | 900 m/s | 0.620 | 6561 J | Plus rapide, plus tendue de près. |
| 300 gr | 19.44 g | 825 m/s | 0.768 | 6616 J | Moins de dérive au vent au-delà de 1 000 m. |

Table de tir, munition **250 gr** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 200 m | 799 m/s | 2.35 | -9 cm | 0.4 mrad | 0.4 mrad | 7 cm à gauche | 0.3 mrad à droite |
| 400 m | 705 m/s | 2.07 | -74 cm | 1.9 mrad | 1.7 mrad | 29 cm à gauche | 0.7 mrad à droite |
| 600 m | 617 m/s | 1.81 | -219 cm | 3.7 mrad | 3.3 mrad | 70 cm à gauche | 1.2 mrad à droite |
| 800 m | 536 m/s | 1.58 | -468 cm | 5.9 mrad | 5.2 mrad | 132 cm à gauche | 1.7 mrad à droite |
| 1000 m | 464 m/s | 1.36 | -854 cm | 8.5 mrad | 7.3 mrad | 222 cm à gauche | 2.2 mrad à droite |
| 1200 m | 402 m/s | 1.18 | -1424 cm | 11.9 mrad | 9.8 mrad | 343 cm à gauche | 2.9 mrad à droite |
| 1400 m | 353 m/s | 1.04 | -2239 cm | 16.0 mrad | 12.7 mrad | 498 cm à gauche | 3.6 mrad à droite |

<a id="50bmg"></a>

## .50 BMG (12,7×99 OTAN)

*Origine : occidental · diamètre de balle 12.95 mm · zéro 300 m · portée en jeu 2000 m*

![Cartouche .50 BMG (12,7×99 OTAN) à l'échelle](images/calibre-50bmg.svg)

Cartouche de mitrailleuse lourde Browning (1921), reprise par les fusils antimatériel. Portée et énergie extrêmes.

**Histoire.** John Browning la dessine à la fin de la Première Guerre mondiale pour une mitrailleuse lourde, en agrandissant la .30-06. La mitrailleuse M2 de 1933, toujours en service, la rend célèbre. En 1967, au Vietnam, Carlos Hathcock monte une lunette sur une M2 et atteint une cible à 2 286 m. Dans les années 1980, Ronnie Barrett crée le fusil M82. En 2002, pendant l'opération Anaconda en Afghanistan, le caporal canadien Rob Furlong réussit un tir à 2 430 m avec un McMillan TAC-50 : un record qui tiendra sept ans.

**Dans le jeu.** Équivalent occidental de la 12,7×108 pour les missions antimatériel. Le fusil est très lourd et oblige à rester immobile.

**Armes :** Barrett M82, McMillan TAC-50

| Munition | Masse | Vitesse | BC G1 | Énergie bouche | Note |
|---|---|---|---|---|---|
| 750 gr match | 48.60 g | 860 m/s | 1.050 | 17972 J | Munition de précision. |

Table de tir, munition **750 gr match** (vent de 5 m/s venant de la droite) :

| Distance | Vitesse | Mach | Chute | Hausse niveau mer | Hausse 2 200 m | Dérive vent | Correction vent |
|---|---|---|---|---|---|---|---|
| 200 m | 801 m/s | 2.35 | 13 cm | -0.7 mrad | -0.7 mrad | 4 cm à gauche | 0.2 mrad à droite |
| 400 m | 745 m/s | 2.19 | -30 cm | 0.7 mrad | 0.7 mrad | 17 cm à gauche | 0.4 mrad à droite |
| 600 m | 690 m/s | 2.03 | -144 cm | 2.4 mrad | 2.2 mrad | 41 cm à gauche | 0.7 mrad à droite |
| 800 m | 639 m/s | 1.88 | -340 cm | 4.3 mrad | 3.9 mrad | 75 cm à gauche | 0.9 mrad à droite |
| 1000 m | 589 m/s | 1.73 | -633 cm | 6.3 mrad | 5.7 mrad | 122 cm à gauche | 1.2 mrad à droite |
| 1200 m | 542 m/s | 1.59 | -1039 cm | 8.7 mrad | 7.7 mrad | 183 cm à gauche | 1.5 mrad à droite |
| 1400 m | 498 m/s | 1.46 | -1579 cm | 11.3 mrad | 9.9 mrad | 259 cm à gauche | 1.8 mrad à droite |
| 1600 m | 457 m/s | 1.34 | -2279 cm | 14.2 mrad | 12.2 mrad | 353 cm à gauche | 2.2 mrad à droite |
| 1800 m | 419 m/s | 1.23 | -3167 cm | 17.6 mrad | 14.8 mrad | 465 cm à gauche | 2.6 mrad à droite |
| 2000 m | 386 m/s | 1.14 | -4279 cm | 21.4 mrad | 17.6 mrad | 598 cm à gauche | 3.0 mrad à droite |

