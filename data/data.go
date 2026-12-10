// Package data embarque les fichiers de données du jeu.
package data

import _ "embed"

// CalibresJSON : catalogue des calibres et munitions.
//
//go:embed calibres.json
var CalibresJSON []byte

// LunettesJSON : catalogue des lunettes.
//
//go:embed lunettes.json
var LunettesJSON []byte
