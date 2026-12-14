# sniper : tâches courantes. « make help » les liste.
GOLANGCI_IMAGE := docker.io/golangci/golangci-lint:v2.15.0
# Podman sans root : keep-id garde l'identité de l'utilisateur dans le conteneur.
CONTAINER_USER := $(if $(shell docker --version 2>/dev/null | grep -i podman),--userns=keep-id,--user $(shell id -u):$(shell id -g))

.PHONY: help build instantane test check lint vuln cover clean doc jouer exercice grigori captures modeles icone installer sources exporter svd importes

## help : liste les cibles
help:
	@grep -h '^## ' $(MAKEFILE_LIST) | sed 's/^## //'

## doc : régénère les images des catalogues, docs/CALIBRES.md et docs/LUNETTES.md depuis data/
doc:
	go run ./cmd/images
	go run ./cmd/doc-calibres > docs/CALIBRES.md
	go run ./cmd/doc-lunettes > docs/LUNETTES.md

## modeles : refait les modèles 3D et le ciel (internal/rendu/modeles/) avec les scripts de blender/ ; demande Blender
MODELES := poste
modeles:
	@for m in $(MODELES); do blender -b --factory-startup -P blender/$$m.py -- $(CURDIR)/internal/rendu/modeles/$$m.glb 2>&1 | grep -E 'faces|Error' ; done
	@blender -b --factory-startup -P blender/fusils.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/cedres.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/rochers.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/immeubles.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/vegetation.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/col.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'faces|Error'
	@blender -b --factory-startup -P blender/montagnes.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E 'dénivelé|Error'
	@blender -b --factory-startup -P blender/ciel.py -- $(CURDIR)/internal/rendu/modeles 2>&1 | grep -E '×|Error'

## sources : refait les modèles avec les scripts, et leurs sources Blender (.blend) dans blender/sources/, à ouvrir et retoucher dans Blender ; écrase les retouches
sources:
	VOLKOV_SOURCES=$(CURDIR)/blender/sources $(MAKE) --no-print-directory modeles

## exporter : refait les modèles (.glb) à partir des sources Blender retouchées (blender/sources/) ; un seul avec M=pickup-1
exporter:
	@blender -b --factory-startup -P blender/exporter.py -- $(CURDIR)/blender/sources $(CURDIR)/internal/rendu/modeles $(M) 2>&1 | grep -E 'faces|exporté|Error|aucun|pas de source'

## svd : refait la source du Dragounov (blender/sources/fusil-svd.blend) depuis le modèle importé blender/models/svd_dragunov_sniper_rifle.glb, puis son .glb
svd:
	@blender -b --factory-startup -P blender/importer.py -- $(CURDIR)/blender/models/svd_dragunov_sniper_rifle.glb fusil-svd 2>&1 | grep -E 'triangles|Error|usage|manque'
	@$(MAKE) --no-print-directory exporter M=fusil-svd

## importes : refait les sources et les modèles des hommes (soldat) et du pick-up (Humvee) depuis blender/models/
importes:
	@for m in homme-1 homme-2; do blender -b --factory-startup -P blender/importer.py -- $(CURDIR)/blender/models/soldier_in_urban_camouflage_from_the_90s.glb $$m 2>&1 | grep -E 'triangles|Error'; done
	@blender -b --factory-startup -P blender/importer.py -- $(CURDIR)/blender/models/ukrainian_m998_humvee_pickup.glb pickup-1 2>&1 | grep -E 'triangles|Error'
	@$(MAKE) --no-print-directory exporter M="homme-1 homme-2 pickup-1"

## icone : redessine l'icône du jeu (internal/rendu/icone.png)
icone:
	go run ./cmd/icone

## installer : compile le jeu et l'ajoute au menu des applications du bureau (icône comprise), dans ~/.local
APPLIS := $(HOME)/.local/share/applications
ICONES := $(HOME)/.local/share/icons/hicolor/256x256/apps
installer: build
	install -Dm644 internal/rendu/icone.png $(ICONES)/volkov.png
	@mkdir -p $(APPLIS)
	printf '[Desktop Entry]\nType=Application\nName=Le Carnet de Volkov\nComment=Tir de précision à longue distance\nExec=$(CURDIR)/bin/volkov\nPath=$(CURDIR)\nIcon=volkov\nStartupWMClass=volkov\nCategories=Game;\nTerminal=false\n' > $(APPLIS)/volkov.desktop
	-update-desktop-database $(APPLIS) 2>/dev/null
	-gtk-update-icon-cache -q $(HOME)/.local/share/icons/hicolor 2>/dev/null

## jouer : lance le jeu, sur la page des chapitres
jouer:
	go run ./cmd/volkov

## exercice : lance le stand d'exercice (choix de l'arme, plaques jusqu'à 1 000 m)
exercice:
	go run ./cmd/volkov -mode exercice

## grigori : lance le stand de Grigori (chapitre 1)
grigori:
	go run ./cmd/volkov -mode grigori

## captures : refait les captures d'écran du README dans assets/
captures: build
	cd assets && ../bin/volkov -capture chapitres.png
	cd assets && ../bin/volkov -mode exercice -capture exercice-choix.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -vue-lunette -cible 6 -hausse 48 -grossissement 12 -calme -capture exercice-lunette-600m.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -cible 6 -hausse 48 -calme -camera-balle -capture-vol -capture exercice-camera-balle.png
	cd assets && ../bin/volkov -calibre 308win -lunette tactique-525 -pluie 3 -vent 6 -heure 3 -vue-lunette -grossissement 10 -cible 8 -hausse 70 -capture exercice-averse-lunette.png
	cd assets && ../bin/volkov -stand foret -calibre 308win -lunette tactique-525 -cible 4 -capture stand-foret.png
	cd assets && ../bin/volkov -stand tour -calibre 308win -lunette tactique-525 -cible 4 -capture stand-tour.png
	cd assets && ../bin/volkov -stand tour -calibre 308win -lunette tactique-525 -vue-lunette -grossissement 12 -cible 11 -calme -capture stand-tour-toit.png
	cd assets && ../bin/volkov -stand montee -calibre 308win -lunette tactique-525 -cible 4 -neige -temp -8 -capture stand-versant-neige.png
	cd assets && ../bin/volkov -mode grigori -capture stand-vue.png
	cd assets && ../bin/volkov -mode grigori -vue-lunette -capture stand-lunette.png
	cd assets && ../bin/volkov -chapitre 2 -vue-lunette -cible 2 -capture chapitre2-lunette.png
	cd assets && ../bin/volkov -chapitre 2 -capture chapitre2-vue.png
	cd assets && ../bin/volkov -chapitre 3 -vue-lunette -grossissement 25 -cible 3 -capture chapitre3-lunette.png
	cd assets && ../bin/volkov -chapitre 4 -vue-lunette -cible 2 -capture chapitre4-lunette.png
	cd assets && ../bin/volkov -chapitre 5 -vue-lunette -grossissement 25 -cible 1 -capture chapitre5-lunette.png
	cd assets && ../bin/volkov -chapitre 6 -vue-lunette -grossissement 25 -cible 2 -capture chapitre6-lunette.png
	cd assets && ../bin/volkov -mode prologue -vue-lunette -objectif 2 -capture prologue-jumelles.png
	cd assets && ../bin/volkov -stand vallee -calibre 308win -lunette tactique-525 -cible 6 -jumelles -capture stand-jumelles.png
	cd assets && ../bin/volkov -chapitre 7 -fin baisse -vue-lunette -grossissement 25 -objectif 2 -capture epilogue-baisse.png
	cd assets && ../bin/volkov -chapitre 7 -fin tir -vue-lunette -grossissement 25 -objectif 2 -capture epilogue-tir.png

## build : compile les programmes dans bin/
build:
	go build -o bin/ ./cmd/...

## instantane : essai local de GoReleaser, sans rien publier : vérifie la configuration et compile le binaire Linux dans dist/
GORELEASER := go run github.com/goreleaser/goreleaser/v2@v2.20.6
instantane:
	$(GORELEASER) check
	$(GORELEASER) build --snapshot --clean --single-target --id volkov-linux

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
