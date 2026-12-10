# Le Carnet de Volkov

Jeu de tir de précision en 3D, en Go. Afghanistan, lunette russe, balistique réaliste.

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

Aucune dépendance externe dans le code : seule la bibliothèque standard de Go est utilisée (govulncheck est un outil du module).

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
cmd/table/            table de tir en ligne de commande
cmd/doc-calibres/     générateur de docs/CALIBRES.md
cmd/doc-lunettes/     générateur de docs/LUNETTES.md
cmd/images/           range les images dans les JSON et docs/images/
docs/                 histoire et fiches
```

## Prochaines étapes

1. **Rendu 3D** avec raylib-go : une vallée en relief, des cibles en acier et le vol de la balle.
2. **Lunette** : vue zoomée, réticule PSO-1 dessiné, tourelles qui cliquent, tremblement et respiration.
3. **Caméra balle** : ralenti en suivant `Balle.Voler`, puis retour en vitesse normale à l'impact.
4. **Indicateurs de vent** : drapeaux, poussière, cerfs-volants et mirage de chaleur.
5. **Carnet de tir** : enregistrement automatique des tirs.
6. Plus tard : dérive due à la rotation de la balle, effet de Coriolis et dispersion propre à chaque arme.
