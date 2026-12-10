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
- **`data/calibres.json`** : 14 calibres et 23 munitions, intégrés au binaire.
- **`docs/CALIBRES.md`** : fiche de chaque calibre, avec des tables de tir calculées au niveau de la mer et à 2 200 m.
- **`docs/HISTOIRE.md`** : base de l'histoire, des personnages et des chapitres.

## Commandes

```
go test ./...                                  # tests du moteur
go run ./cmd/table -liste                      # liste des calibres et munitions
go run ./cmd/table -calibre 762x54r -alt 2200 -temp 28 -hum 20 -vent 6 -heure 3 -site -15
go run ./cmd/doc-calibres > docs/CALIBRES.md   # régénérer la fiche après modification du JSON
```

Aucune dépendance externe pour l'instant : seule la bibliothèque standard de Go est utilisée.

## Structure

```
data/                 données du jeu (JSON intégré au binaire)
internal/balistique/  physique du tir
internal/munitions/   chargement du catalogue
cmd/table/            table de tir en ligne de commande
cmd/doc-calibres/     générateur de docs/CALIBRES.md
docs/                 histoire et fiches
```

## Prochaines étapes

1. **Rendu 3D** avec raylib-go : une vallée en relief, des cibles en acier et le vol de la balle.
2. **Lunette** : vue zoomée, réticule PSO-1 dessiné, tourelles qui cliquent, tremblement et respiration.
3. **Caméra balle** : ralenti en suivant `Balle.Avancer`, puis retour en vitesse normale à l'impact.
4. **Indicateurs de vent** : drapeaux, poussière, cerfs-volants et mirage de chaleur.
5. **Carnet de tir** : enregistrement automatique des tirs.
6. Plus tard : dérive due à la rotation de la balle, effet de Coriolis et dispersion propre à chaque arme.
