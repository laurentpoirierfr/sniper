// Package illustrations dessine les images des catalogues en SVG, à partir
// des données elles-mêmes : le profil de chaque cartouche à l'échelle et le
// réticule de chaque lunette. Les images sont rangées dans les JSON sous forme
// de data URI base64 par la commande cmd/images.
package illustrations

import (
	"encoding/base64"
	"fmt"
	"html"
	"strings"
)

// PrefixeDataURI précède le SVG encodé en base64 dans les JSON.
const PrefixeDataURI = "data:image/svg+xml;base64,"

// DataURI encode un SVG en data URI base64.
func DataURI(svg string) string {
	return PrefixeDataURI + base64.StdEncoding.EncodeToString([]byte(svg))
}

// DecoderDataURI renvoie le SVG contenu dans une data URI base64.
func DecoderDataURI(uri string) (string, error) {
	if !strings.HasPrefix(uri, PrefixeDataURI) {
		return "", fmt.Errorf("data URI SVG attendue, reçu %.40q", uri)
	}
	b, err := base64.StdEncoding.DecodeString(uri[len(PrefixeDataURI):])
	return string(b), err
}

// svg accumule les éléments d'une image.
type svg struct{ b strings.Builder }

func (s *svg) f(format string, a ...any) { fmt.Fprintf(&s.b, format, a...) }

// texte écrit un texte échappé pour XML.
func (s *svg) texte(x, y, taille float64, attrs, contenu string) {
	s.f(`<text x="%.2f" y="%.2f" font-size="%.2f" font-family="sans-serif" %s>%s</text>`+"\n",
		x, y, taille, attrs, html.EscapeString(contenu))
}

// mm écrit une longueur à la française : 7,62 ; 71,1 ; 108.
func mm(v float64) string {
	return strings.ReplaceAll(strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), "."), ".", ",")
}
