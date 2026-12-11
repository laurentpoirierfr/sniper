// Paquet modeles : les modèles 3D du jeu, fabriqués par les scripts du
// dossier blender (make modeles) et embarqués dans le binaire.
package modeles

import "embed"

// Fichiers : les modèles, au format glTF binaire, les panoramas du ciel et les cartes des montagnes.
//
//go:embed *.glb *.jpg *.png
var Fichiers embed.FS
