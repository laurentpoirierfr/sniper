# sniper : tâches courantes. « make help » les liste.
GOLANGCI_IMAGE := docker.io/golangci/golangci-lint:v2.15.0
# Podman sans root : keep-id garde l'identité de l'utilisateur dans le conteneur.
CONTAINER_USER := $(if $(shell docker --version 2>/dev/null | grep -i podman),--userns=keep-id,--user $(shell id -u):$(shell id -g))

.PHONY: help build test check lint vuln cover clean doc jouer grigori captures modeles

## help : liste les cibles
help:
	@grep -h '^## ' $(MAKEFILE_LIST) | sed 's/^## //'

## doc : régénère les images des catalogues, docs/CALIBRES.md et docs/LUNETTES.md depuis data/
doc:
	go run ./cmd/images
	go run ./cmd/doc-calibres > docs/CALIBRES.md
	go run ./cmd/doc-lunettes > docs/LUNETTES.md

## modeles : refait les modèles 3D (internal/rendu/modeles/*.glb) avec les scripts de blender/ ; demande Blender
MODELES := poste
modeles:
	@for m in $(MODELES); do blender -b --factory-startup -P blender/$$m.py -- $(CURDIR)/internal/rendu/modeles/$$m.glb 2>&1 | grep -E 'faces|Error' ; done
	@blender -b --factory-startup -P blender/fusils.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/cedres.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/rochers.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/immeubles.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'

## jouer : lance le stand d'exercice (choix de l'arme, plaques jusqu'à 1 000 m)
jouer:
	go run ./cmd/volkov

## grigori : lance le stand de Grigori (chapitre 1)
grigori:
	go run ./cmd/volkov -mode grigori

## captures : refait les captures d'écran du README dans assets/
captures: build
	cd assets && ../bin/volkov -capture exercice-choix.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -vue-lunette -cible 6 -hausse 48 -grossissement 12 -calme -capture exercice-lunette-600m.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -cible 6 -hausse 48 -calme -camera-balle -capture-vol -capture exercice-camera-balle.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -pluie 3 -vent 6 -heure 3 -vue-lunette -grossissement 10 -cible 8 -hausse 70 -capture exercice-averse-lunette.png
	cd assets && ../bin/volkov -stand foret -calibre 308win -lunette tactique-525 -cible 4 -capture stand-foret.png
	cd assets && ../bin/volkov -stand tour -calibre 308win -lunette tactique-525 -cible 4 -capture stand-tour.png
	cd assets && ../bin/volkov -stand montee -calibre 308win -lunette tactique-525 -cible 4 -neige -temp -8 -capture stand-versant-neige.png
	cd assets && ../bin/volkov -mode grigori -capture stand-vue.png
	cd assets && ../bin/volkov -mode grigori -vue-lunette -capture stand-lunette.png

## build : compile les programmes dans bin/
build:
	go build -o bin/ ./cmd/...

## test : lance tous les tests
test:
	go test ./...

## check : formatage, analyse statique et tests (avant chaque commit)
check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test -short ./...

## lint : golangci-lint, dans son conteneur (rien à installer)
lint:
	docker run --rm --volume "$(CURDIR):/app" --workdir /app $(CONTAINER_USER) -e HOME=/tmp \
		-e GOFLAGS=-buildvcs=false -e CGO_ENABLED=0 $(GOLANGCI_IMAGE) golangci-lint run ./...

## vuln : vulnérabilités connues des dépendances
vuln:
	go tool govulncheck ./...

## cover : couverture des tests, en HTML
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## clean : supprime les fichiers produits
clean:
	rm -rf bin coverage.out coverage.html
