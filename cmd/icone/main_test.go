package main

import (
	"image/png"
	"os"
	"testing"
)

// L'icône embarquée est carrée, transparente dans les coins, opaque au centre.
func TestIcone(t *testing.T) {
	f, err := os.Open("../../internal/rendu/icone.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != taille || b.Dy() != taille {
		t.Fatalf("icône de %v", b)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("coin opaque : %d", a)
	}
	if _, _, _, a := img.At(taille/2, taille/2).RGBA(); a != 0xffff {
		t.Errorf("centre transparent : %d", a)
	}
}
