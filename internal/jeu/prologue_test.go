package jeu

import (
	"math"
	"testing"

	"github.com/laurentpoirierfr/sniper/internal/balistique"
)

// Le prologue : aux jumelles, on ne tire pas ; ce qu'il faut regarder se
// voit du poste ; chaque estimation propose la bonne distance, que la
// règle des millièmes retrouve ; une mauvaise réponse ne fait pas échouer.
func TestPrologue(t *testing.T) {
	p := ouvrir(t, "arrivee", OptionsStand{Mission: "prologue", SansTremblement: true})
	m := p.Mission
	if !p.Jumelles || p.Tirer() || len(m.Objectifs) != 5 || len(p.Blocs) != len(village) {
		t.Fatalf("jumelles %v, %d objectifs, %d maisons", p.Jumelles, len(m.Objectifs), len(p.Blocs))
	}
	tailles := map[int]float64{1: hautCamion, 2: hautPickup, 4: hautMaison}
	for k, o := range m.Objectifs {
		q := vec{}
		switch {
		case o.Observe != nil:
			q = o.Observe.Point
		case o.Estime != nil:
			q = o.Estime.Point
		}
		// Rien ne cache le point : ni le relief, ni une maison, ni un autre objet.
		for s := 1; s < 100; s++ {
			r := p.Oeil.Add(q.Sub(p.Oeil).Mul(float64(s) / 100))
			if r.Y < p.Relief.Hauteur(r.X, r.Z)+0.3 {
				t.Fatalf("« %s » caché par le relief", o.Texte)
			}
		}
		for j, b := range p.Blocs {
			if f, ok := b.Traverse(p.Oeil, q); ok && f < 0.97 {
				t.Fatalf("« %s » caché par la maison %d", o.Texte, j)
			}
		}
		pt := balistique.PointageVers(p.Oeil, q)
		p.AzimutDeg, p.SiteDeg = pt.AzimutDeg, pt.SiteDeg
		if o.Observe != nil {
			p.Observer(2.1, true)
		} else {
			e := o.Estime
			if p.EstimationVisee() != k {
				t.Fatalf("« %s » : estimation visée %d", o.Texte, p.EstimationVisee())
			}
			// La règle : taille × 1000 / millièmes.
			d := q.Sub(p.Oeil).Norme()
			mils := tailles[k] * 1000 / d
			trouve := tailles[k] * 1000 / mils
			t.Logf("%s : %.1f millièmes, %.0f m ; choix %v", o.Texte, mils, d, e.Choix)
			if math.Abs(e.Choix[e.Bonne]-trouve) > 5 || e.Choix[0] == e.Choix[1] || e.Choix[1] == e.Choix[2] {
				t.Fatalf("« %s » : choix %v, bonne %d, juste %.0f", o.Texte, e.Choix, e.Bonne, trouve)
			}
			if m.Estimer(k, (e.Bonne+1)%3) || m.Etat != EnCours || e.Essais != 1 {
				t.Fatalf("« %s » : la mauvaise réponse passe, ou fait échouer", o.Texte)
			}
			if !m.Estimer(k, e.Bonne) {
				t.Fatalf("« %s » : la bonne réponse ne passe pas", o.Texte)
			}
		}
		if !m.Objectifs[k].Fait {
			t.Fatalf("« %s » pas atteint", o.Texte)
		}
	}
	if m.Etat != Reussie {
		t.Fatalf("état %v", m.Etat)
	}
}
