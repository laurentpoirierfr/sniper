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

func TestRocher(t *testing.T) {
	r := Rocher{Centre: balistique.Vec3{X: 100, Y: 0, Z: 0}, Rayon: 2, Aplat: 0.5}
	// De face, à mi-hauteur : la balle entre à x = 98.
	f, ok := r.Traverse(balistique.Vec3{X: 90}, balistique.Vec3{X: 110})
	if !ok || math.Abs(90+20*f-98) > 1e-9 {
		t.Fatalf("de face : %v %.4f", ok, f)
	}
	// Au-dessus du rocher aplati (demi-hauteur 1 m) : rien.
	if _, ok := r.Traverse(balistique.Vec3{X: 90, Y: 1.2}, balistique.Vec3{X: 110, Y: 1.2}); ok {
		t.Fatal("la balle passe au-dessus")
	}
	// À côté, ou trop court.
	if _, ok := r.Traverse(balistique.Vec3{X: 90, Z: 2.1}, balistique.Vec3{X: 110, Z: 2.1}); ok {
		t.Fatal("la balle passe à côté")
	}
	if _, ok := r.Traverse(balistique.Vec3{X: 90}, balistique.Vec3{X: 97}); ok {
		t.Fatal("segment trop court")
	}
}
