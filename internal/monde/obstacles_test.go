package monde

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

func TestArbre(t *testing.T) {
	a := Arbre{Pied: balistique.Vec3{X: 10}, Rayon: 0.3, Hauteur: 20}
	f, ok := a.Traverse(balistique.Vec3{Y: 1}, balistique.Vec3{X: 20, Y: 1})
	if !ok || math.Abs(f*20-9.7) > 1e-9 {
		t.Fatalf("tronc traversé en %v, %v", f*20, ok)
	}
	if _, ok := a.Traverse(balistique.Vec3{Y: 1, Z: 0.5}, balistique.Vec3{X: 20, Y: 1, Z: 0.5}); ok {
		t.Fatal("balle à 50 cm du tronc arrêtée")
	}
	if _, ok := a.Traverse(balistique.Vec3{Y: 25}, balistique.Vec3{X: 20, Y: 25}); ok {
		t.Fatal("balle au-dessus de l'arbre arrêtée")
	}
}

func TestBloc(t *testing.T) {
	k := Bloc{Min: balistique.Vec3{X: 10, Y: 0, Z: -5}, Max: balistique.Vec3{X: 20, Y: 30, Z: 5}}
	f, ok := k.Traverse(balistique.Vec3{Y: 10}, balistique.Vec3{X: 40, Y: 10})
	if !ok || math.Abs(f*40-10) > 1e-9 {
		t.Fatalf("mur touché en %v, %v", f*40, ok)
	}
	if _, ok := k.Traverse(balistique.Vec3{Y: 31}, balistique.Vec3{X: 40, Y: 31}); ok {
		t.Fatal("balle au-dessus du toit arrêtée")
	}
	// Tir plongeant sur le toit.
	if f, ok := k.Traverse(balistique.Vec3{X: 15, Y: 40}, balistique.Vec3{X: 15, Y: 20}); !ok || math.Abs(f-0.5) > 1e-9 {
		t.Fatalf("toit touché en %v, %v", f, ok)
	}
}
