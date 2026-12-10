# Le Carnet de Volkov

Jeu de tir de précision en 3D, en Go. Afghanistan, lunette russe, balistique réaliste.

## Jouer

```
make jouer                                          # le stand de Grigori, à la .22 LR
go run ./cmd/volkov -calibre 762x54r -lunette pso1  # le même stand au Dragounov
go run ./cmd/volkov -calibre 308win                 # la .308 de Lina, lunette tactique en mrad
go run ./cmd/volkov -calme                          # sans vent, pour régler l'arme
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
| V | afficher ou masquer l'aide au vent |
| Tab (maintenu) | carnet de tir |
| H | afficher ou masquer l'aide |
| F11 | plein écran |

### Le stand du vieil homme

Une vallée à 2 200 m d'altitude, la table de tir de Grigori et trois plaques en acier suspendues à 50, 100 et 150 m. Des drapeaux montrent le vent, qui forcit et tourne par rafales. Le son du gong revient avec le retard dû à la distance.

![Le stand, vue du tireur après un tir sur la plaque de 50 m](assets/stand-vue.png)

Dans la lunette de la TOZ-8 : le chevron, l'échelle de dérive en millièmes et la courbe de distance que Grigori a barrée d'un trait d'encre. La visée tremble avec la respiration.

![Vue dans la lunette de la TOZ-8](assets/stand-lunette.png)

La caméra qui suit la balle s'arrête un instant sur l'impact : la trace de plomb reste sur la plaque, qui se balance sous le choc.

![La caméra qui suit la balle, au moment de l'impact](assets/stand-camera-balle.png)

### Prérequis

Le rendu utilise [raylib-go](https://github.com/gen2brain/raylib-go), qui se compile avec cgo. Sous Debian ou Ubuntu :

```
sudo apt install gcc libgl1-mesa-dev libegl-dev libx11-dev libxrandr-dev libxinerama-dev \
  libxcursor-dev libxi-dev libdrm-dev libgbm-dev libwayland-dev libxkbcommon-dev
```

La même fenêtre fonctionne sous Wayland et sous X11. Sans ces en-têtes, `go build -tags glfw ./cmd/volkov` utilise l'ancien backend GLFW, qui n'a pas besoin de `libdrm-dev` ni de `libgbm-dev`.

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
- **`internal/monde`** : ce que la balle peut toucher, sans dépendance graphique.
  - Relief plat ou en grille d'altitudes interpolées, utilisé comme sol.
  - Plaques en acier rondes, avec la position de l'impact vue du tireur.
- **`data/calibres.json`** : 14 calibres et 23 munitions, avec leur histoire, intégrés au binaire.
- **`data/lunettes.json`** : 6 lunettes (PU, PSO-1, PSO-1-1, celle de la TOZ de Grigori, une lunette tactique en mrad, la Leupold M3A du M24), chargées par `internal/optiques` et converties en tourelles et tambours du moteur.
- **`docs/CALIBRES.md`** : fiche de chaque calibre, avec des tables de tir calculées au niveau de la mer et à 2 200 m.
- **`docs/LUNETTES.md`** : fiche de chaque lunette, avec les repères des tambours et leur écart en montagne.
- **Illustrations** : chaque calibre et chaque lunette a une image SVG dessinée par `internal/illustrations` à partir de ses données (profil de la cartouche à l'échelle, réticule vu dans la lunette), rangée dans le JSON (champ `image`, data URI base64) et dans `docs/images/`.
- **`docs/HISTOIRE.md`** : base de l'histoire, des personnages et des chapitres.
- **`internal/jeu`** : l'état et les règles d'une partie, sans rendu et testés : réglages de la lunette, tremblement et souffle, vent qui change, tir, impact, carnet de tir avec l'écart de chaque balle dans le plan de la cible visée.
- **`internal/rendu`** et **`cmd/volkov`** : le jeu en 3D avec raylib. Le relief dessiné est exactement celui que touche la balle (même grille, découpée en triangles de la même façon).

## Commandes

```
make help                                      # liste des tâches
make check                                     # formatage, go vet et tests (avant chaque commit)
make lint                                      # golangci-lint, dans son conteneur
make vuln                                      # vulnérabilités connues (govulncheck)
make doc                                       # régénère les images et les fiches après modification d'un JSON
go run ./cmd/table -liste                      # liste des calibres et munitions
go run ./cmd/table -calibre 762x54r -alt 2200 -temp 28 -hum 20 -vent 6 -heure 3 -site -15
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
cmd/doc-calibres/     générateur de docs/CALIBRES.md
cmd/doc-lunettes/     générateur de docs/LUNETTES.md
cmd/images/           range les images dans les JSON et docs/images/
docs/                 histoire et fiches
```

## Prochaines étapes

1. **Indicateurs de vent** : poussière, herbes, cerfs-volants de Bilal et mirage de chaleur.
2. **Lunette** : clics sonores des tourelles, parallaxe, éclairage du réticule réglable.
3. **Carnet** : pages de Grigori, annotations du joueur, sauvegarde entre les parties.
4. **Chapitre 2** : la route en lacets, tir vers le bas au Dragounov pour couvrir un convoi.
5. Plus tard : dérive due à la rotation de la balle, effet de Coriolis et dispersion propre à chaque arme.
