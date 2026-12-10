// Paquet modeles : les modèles 3D du jeu, fabriqués par les scripts du
// dossier blender (make modeles) et embarqués dans le binaire.
package modeles

import "embed"

// Fichiers : les modèles, au format glTF binaire.
//
//go:embed *.glb
var Fichiers embed.FS
