"""Le matériel des Hommes du Col. Au chapitre 2, leur barrage : leur
pick-up, leur radio sur une caisse, leur générateur, les fûts qui barrent
la route, deux d'entre eux ; et un camion du convoi qui attend plus bas.
Au chapitre 3, leur relais : un panneau solaire, une parabole et le mât
qui porte le boîtier radio. Au chapitre 4, les projecteurs de leur camp. Au chapitre 5, leur
mitrailleuse lourde.

    blender -b --factory-startup -P blender/col.py -- dossier [dossier_apercus]

L'avant de chaque modèle regarde +x ; l'origine est au sol, au milieu.
Les dimensions sont celles des boîtes sur lesquelles bute la balle dans le
jeu (internal/jeu/objets.go)."""

import math
import os
import sys

from mathutils import Matrix, Vector

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

CARROSSERIE = (0.70, 0.66, 0.58)  # un blanc poussiéreux
BACHE = (0.82, 0.82, 0.79)
BLEU_ONG = (0.16, 0.36, 0.62)
VITRE = (0.08, 0.09, 0.10)
PNEU = (0.07, 0.07, 0.07)
JANTE = (0.35, 0.35, 0.33)
BOIS = (0.46, 0.34, 0.21)
OLIVE = (0.25, 0.26, 0.17)
NOIR = (0.08, 0.08, 0.08)
ROUGE = (0.62, 0.13, 0.08)
JAUNE = (0.75, 0.58, 0.14)
PEAU = (0.46, 0.31, 0.23)


def roue(nom, x, y, r, larg):
    c.cylindre(nom, (x, y - larg / 2, r), (x, y + larg / 2, r), r, PNEU, cotes=14)
    c.cylindre(nom + "-jante", (x, y - larg / 2 - 0.005, r), (x, y + larg / 2 + 0.005, r), r * 0.55, JANTE, cotes=10)


CHROME = (0.55, 0.55, 0.53)
ORANGE = (0.85, 0.45, 0.08)
PHARE = (0.85, 0.85, 0.78)


def pneu(nom, x, y, r, larg, cote):
    """Une roue vue de son côté extérieur (cote : +1 à gauche, −1 à
    droite) : le pneu avec ses flancs bombés et ses crampons, la jante au
    voile creux, le moyeu et ses six écrous."""
    a = Vector((x, y - cote * larg / 2, r))
    b = a + Vector((0, cote, 0))
    c.tour(nom, a, b, [(0, r * 0.6), (0.012, r * 0.88), (0.035, r * 0.985), (0.04, r, True),
                       (larg - 0.04, r, True), (larg - 0.035, r * 0.985), (larg - 0.012, r * 0.88),
                       (larg, r * 0.64)], PNEU, 32, 0.035)
    j = c.tour(nom + "-jante", a, b, [(larg - 0.03, r * 0.63), (larg + 0.002, r * 0.63), (larg + 0.002, r * 0.58),
                                       (larg - 0.03, r * 0.5), (larg - 0.026, r * 0.25), (larg + 0.006, r * 0.2),
                                       (larg + 0.012, r * 0.1)], JANTE, 20)
    j["brillant"] = 0.2
    for k in range(6):
        ang = 2 * math.pi * k / 6
        p = a + Vector((math.cos(ang) * r * 0.32, 0, math.sin(ang) * r * 0.32))
        c.cylindre(nom + f"-ecrou{k}", p + Vector((0, cote * (larg - 0.02), 0)),
                   p + Vector((0, cote * (larg + 0.004), 0)), r * 0.045, JANTE, 6)


def arc(xc, zc, r, a0, a1, n=10):
    """Les points d'un arc de cercle dans le plan (x, z), de a0 à a1."""
    return [(xc + r * math.cos(a0 + (a1 - a0) * k / n), zc + r * math.sin(a0 + (a1 - a0) * k / n)) for k in range(n + 1)]


def vitre(nom, pts, couleur=VITRE):
    """Une vitre : un polygone plat posé sur la carrosserie."""
    import bmesh
    bm = bmesh.new()
    f = bm.faces.new([bm.verts.new(p) for p in pts])
    f.smooth = False
    ob = c.objet(nom, bm)
    ob["couleur"] = couleur
    ob["brillant"] = 0.5
    return ob


def pickup():
    """Un pick-up à cabine simple, 5,3 m sur 1,86 m : la caisse découpée
    autour des roues, la cabine au pare-brise incliné, la benne. La
    poussière de la piste monte sur le bas de caisse."""
    R, ZR = 0.38, 0.38  # roues
    XAV, XAR = 1.72, -1.45
    RA = 0.44  # rayon des passages de roue
    da = math.asin((0.5 - ZR) / RA)

    def passage(xw):
        return arc(xw, ZR, RA, math.pi - da, da)

    # La caisse vue de côté : bas de caisse, passages de roue, la benne
    # plus basse que le capot.
    contour = [(-2.62, 0.5)] + passage(XAR) + passage(XAV) + [
        (2.62, 0.5), (2.64, 0.98), (1.42, 1.02), (-0.25, 1.02), (-0.25, 0.9), (-2.62, 0.9)]
    caisse = c.extrusion("caisse", contour, -0.9, 0.9, CARROSSERIE)
    c.poussiereux(caisse, 0.8)
    # Le dessous : châssis, essieux et l'ombre des passages de roue.
    c.pave("chassis", (0.05, 0, 0.42), (4.6, 0.8, 0.16), NOIR)
    for xw in (XAV, XAR):
        c.pave("passage", (xw, 0, 0.6), (0.86, 1.3, 0.44), NOIR)
        for s in (-1, 1):
            pneu(f"roue{s}{xw}", xw, s * 0.8, R, 0.26, s)
            # L'élargisseur, au ras du pneu.
            bande = arc(xw, ZR, RA + 0.06, math.pi - da * 0.6, da * 0.6) + list(reversed(arc(xw, ZR, RA, math.pi - da, da)))
            e = c.extrusion(f"elargisseur{s}{xw}", bande, s * 0.88, s * 0.93, c.teinte(CARROSSERIE, 0.92))
            c.poussiereux(e, 0.8)
            # La bavette, derrière la roue.
            c.pave(f"bavette{s}{xw}", (xw - 0.5, s * 0.8, 0.36), (0.01, 0.24, 0.28), NOIR)
    # Le capot, bombé, qui descend vers la calandre.
    c.profile("capot", [(1.42, 0.97, 1.1, 0.88), (2.5, 0.97, 1.07, 0.88), (2.64, 0.95, 1.0, 0.87)], CARROSSERIE, 0.3)
    # La cabine : le pare-brise incliné de (0,95 ; 1,84) à (1,42 ; 1,14).
    c.profile("cabine", [(-0.25, 1.0, 1.84, 0.86), (0.95, 1.0, 1.84, 0.86), (1.42, 1.0, 1.14, 0.86)], CARROSSERIE, 0.12)
    pente = Vector((0.47, 0, -0.7)).normalized()
    nrm = Vector((0.7, 0, 0.47)).normalized() * 0.006
    haut, bas = Vector((0.95, 0, 1.84)) + pente * 0.08, Vector((0.95, 0, 1.84)) + pente * 0.76
    vitre("pare-brise", [haut + nrm + Vector((0, 0.74, 0)), haut + nrm + Vector((0, -0.74, 0)),
                         bas + nrm + Vector((0, -0.78, 0)), bas + nrm + Vector((0, 0.78, 0))])
    for s in (-1, 1):
        y = s * 0.866
        # La vitre de portière, qui suit le montant du pare-brise, et la
        # petite vitre arrière de custode.
        porte = [(0.22, 1.38), (1.17, 1.38), (0.93, 1.76), (0.22, 1.76)]
        custode = [(-0.16, 1.38), (0.12, 1.38), (0.12, 1.76), (-0.16, 1.76)]
        for nom, pts in (("vitre", porte), ("custode", custode)):
            q = [(x, y, z) for x, z in pts]
            vitre(f"{nom}{s}", q if s > 0 else list(reversed(q)))
        # La portière : ses jointures, sa poignée, et le rétroviseur.
        c.pave(f"jointure{s}", (0.17, s * 0.902, 1.2), (0.008, 0.01, 0.62), NOIR)
        c.pave(f"jointure-av{s}", (1.3, s * 0.902, 1.03), (0.008, 0.01, 0.42), NOIR)
        c.pave(f"seuil{s}", (0.74, s * 0.902, 0.62), (1.14, 0.01, 0.008), NOIR)
        c.pave(f"poignee{s}", (0.32, s * 0.9, 1.3), (0.12, 0.02, 0.03), CHROME, 0.005)
        c.pave(f"retro-bras{s}", (1.12, s * 0.9, 1.4), (0.04, 0.08, 0.03), NOIR)
        c.pave(f"retro{s}", (1.1, s * 0.955, 1.45), (0.05, 0.08, 0.16), NOIR, 0.015)
        # Les phares ronds et leur cerclage, le clignotant dessous.
        cp = c.tour(f"phare{s}", (2.6, s * 0.66, 0.88), (3.6, s * 0.66, 0.88),
                    [(0.0, 0.095), (0.045, 0.095), (0.05, 0.08), (0.045, 0.0)], CHROME, 20)
        cp["brillant"] = 0.4
        verre = [(2.652, s * 0.66 + 0.075 * math.cos(2 * math.pi * k / 16), 0.88 + 0.075 * math.sin(2 * math.pi * k / 16))
                 for k in range(16)]
        vitre(f"verre{s}", verre if s < 0 else list(reversed(verre)), PHARE)
        c.pave(f"clignotant{s}", (2.64, s * 0.66, 0.74), (0.03, 0.14, 0.06), ORANGE)
        # Les feux arrière, en haut des ridelles.
        c.pave(f"feu{s}", (-2.635, s * 0.82, 1.1), (0.03, 0.12, 0.2), (0.6, 0.08, 0.06))
        # Les ridelles de la benne, et leur rebord.
        r = c.pave(f"ridelle{s}", (-1.42, s * 0.875, 1.075), (2.4, 0.05, 0.35), CARROSSERIE, 0.01)
        c.pave(f"rebord{s}", (-1.42, s * 0.88, 1.255), (2.4, 0.08, 0.025), c.teinte(CARROSSERIE, 0.9), 0.008)
    # La calandre et ses barreaux.
    c.pave("calandre", (2.635, 0, 0.86), (0.03, 0.96, 0.24), NOIR)
    c.paves("barreaux", [((2.655, 0, 0.77 + k * 0.045), (0.015, 0.94, 0.012), None) for k in range(5)], CHROME)
    pc = c.pave("pare-chocs", (2.6, 0, 0.6), (0.12, 1.86, 0.17), CHROME, 0.03)
    pc["brillant"] = 0.3
    c.poussiereux(pc, 0.8, 0.05)
    c.pave("plaque", (2.665, 0, 0.6), (0.01, 0.42, 0.1), (0.85, 0.85, 0.8))
    # L'arrière : le hayon, sa poignée, le pare-chocs et la plaque.
    c.pave("plateau", (-1.42, 0, 0.92), (2.4, 1.7, 0.04), c.teinte(CARROSSERIE, 0.85))
    c.pave("hayon", (-2.6, 0, 1.075), (0.05, 1.8, 0.35), CARROSSERIE, 0.01)
    c.pave("hayon-poignee", (-2.63, 0, 1.18), (0.02, 0.18, 0.04), NOIR)
    pa = c.pave("pare-chocs-ar", (-2.58, 0, 0.58), (0.1, 1.8, 0.14), NOIR, 0.02)
    c.poussiereux(pa, 0.8, 0.05)
    c.pave("plaque-ar", (-2.635, 0, 0.72), (0.01, 0.42, 0.1), (0.85, 0.85, 0.8))
    # L'antenne, sur l'aile avant gauche.
    c.cylindre("antenne", (1.5, 0.82, 1.02), (1.4, 0.82, 1.85), 0.004, NOIR, 4)
    # Un bidon et une bâche roulée dans la benne.
    c.cylindre("bidon", (-1.9, 0.45, 0.94), (-1.9, 0.45, 1.36), 0.15, (0.2, 0.32, 0.18))
    c.cylindre("bache", (-1.1, -0.82, 1.1), (-1.1, 0.82, 1.1), 0.16, (0.35, 0.33, 0.25))


def radio():
    """Une radio de campagne sur une caisse, son antenne fouet, sa batterie."""
    c.pave("caisse", (0, 0, 0.2), (0.6, 0.42, 0.4), BOIS, 0.01)["trame"] = 0.1
    c.pave("poste", (0, 0, 0.53), (0.38, 0.26, 0.26), OLIVE, 0.015)
    c.pave("facade", (0.192, 0, 0.55), (0.01, 0.22, 0.18), NOIR)
    for k, y in enumerate((-0.06, 0.0, 0.06)):
        c.cylindre(f"bouton{k}", (0.195, y, 0.58), (0.22, y, 0.58), 0.016, JANTE, cotes=8)
    c.cylindre("antenne", (-0.12, 0.08, 0.66), (-0.12, 0.08, 2.6), 0.012, NOIR, cotes=6, rayon_b=0.006)
    c.pave("combine", (0.05, -0.2, 0.42), (0.2, 0.06, 0.06), NOIR)
    c.pave("batterie", (-0.12, 0.36, 0.13), (0.26, 0.18, 0.26), NOIR, 0.01)


def generateur():
    """Un groupe électrogène dans son cadre de tubes, réservoir rouge."""
    for x in (-0.33, 0.33):
        for y in (-0.24, 0.24):
            c.cylindre(f"montant{x}{y}", (x, y, 0.02), (x, y, 0.56), 0.018, NOIR, cotes=6)
        c.cylindre(f"traverse{x}", (x, -0.24, 0.56), (x, 0.24, 0.56), 0.018, NOIR, cotes=6)
        c.cylindre(f"semelle{x}", (x, -0.24, 0.03), (x, 0.24, 0.03), 0.018, NOIR, cotes=6)
    for y in (-0.24, 0.24):
        c.cylindre(f"longeron{y}", (-0.33, y, 0.56), (0.33, y, 0.56), 0.018, NOIR, cotes=6)
        c.cylindre(f"patin{y}", (-0.33, y, 0.03), (0.33, y, 0.03), 0.018, NOIR, cotes=6)
    c.pave("reservoir", (-0.02, 0, 0.47), (0.5, 0.4, 0.15), ROUGE, 0.03)
    c.pave("moteur", (0.1, 0, 0.23), (0.32, 0.32, 0.3), (0.2, 0.2, 0.2), 0.02)
    c.cylindre("alternateur", (-0.32, 0, 0.23), (-0.05, 0, 0.23), 0.13, JAUNE, cotes=14)
    c.cylindre("pot", (0.2, 0.17, 0.3), (0.2, 0.17, 0.42), 0.04, NOIR, cotes=8)
    c.cylindre("cable", (-0.33, 0.1, 0.25), (-1.2, 0.6, 0.02), 0.012, NOIR, cotes=5)


def fut(couleur):
    """Un fût de 200 l, avec ses deux cerclages."""
    c.cylindre("fut", (0, 0, 0), (0, 0, 0.88), 0.29, couleur, cotes=16)["trame"] = 0.12
    for z in (0.3, 0.6):
        c.cylindre(f"cercle{z}", (0, 0, z - 0.015), (0, 0, z + 0.015), 0.297, c.teinte(couleur, 0.8), cotes=16)


def abri():
    """Un abri de bâche bleue tendue entre deux perches, en appentis : le
    haut à l'arrière (−x), le bas devant."""
    bleu = (0.12, 0.32, 0.62)
    for y in (-1.15, 1.15):
        c.cylindre(f"perche{y}", (-1.3, y, 0), (-1.3, y, 1.9), 0.03, BOIS, cotes=6)
        c.cylindre(f"piquet{y}", (1.4, y, 0), (1.4, y, 0.5), 0.025, BOIS, cotes=6)
    # La bâche : une plaque mince, inclinée de la perche aux piquets.
    import bmesh
    bm = bmesh.new()
    pts = [(-1.35, -1.2, 1.92), (-1.35, 1.2, 1.92), (1.45, 1.2, 0.5), (1.45, -1.2, 0.5)]
    haut = [bm.verts.new(p) for p in pts]
    bas = [bm.verts.new((x, y, z - 0.02)) for x, y, z in pts]
    bm.faces.new(haut)
    bm.faces.new(list(reversed(bas)))
    for i in range(4):
        j = (i + 1) % 4
        bm.faces.new((haut[i], bas[i], bas[j], haut[j]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    c.objet("bache", bm)["couleur"] = bleu
    c.pave("couverture", (0.2, 0.3, 0.05), (1.6, 0.9, 0.1), (0.35, 0.18, 0.12), 0.02)


def tente():
    """Une tente canadienne de toile kaki : deux pans sur un faîte."""
    import bmesh
    kaki = (0.40, 0.38, 0.24)
    bm = bmesh.new()
    l, d, h = 1.6, 1.2, 1.75
    a = [bm.verts.new(p) for p in ((-l, -d, 0), (l, -d, 0), (l, 0, h), (-l, 0, h), (-l, d, 0), (l, d, 0))]
    bm.faces.new((a[0], a[1], a[2], a[3]))
    bm.faces.new((a[3], a[2], a[5], a[4]))
    bm.faces.new((a[1], a[5], a[2]))  # les pignons
    bm.faces.new((a[0], a[3], a[4]))
    bm.faces.new((a[0], a[4], a[5], a[1]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    t = c.objet("tente", bm)
    t["couleur"] = kaki
    t["trame"] = 0.08
    c.pave("porte", (l + 0.005, 0, 0.55), (0.01, 0.7, 1.1), (0.12, 0.11, 0.08))
    for k, y in enumerate((-0.4, 0.5)):
        c.cylindre(f"jerrican{k}", (l + 0.5, y, 0), (l + 0.5, y, 0.46), 0.14, (0.3, 0.34, 0.2), cotes=6)


def quad(nom, coins, epaisseur, couleur):
    """Une plaque mince à quatre coins (dans l'ordre), d'une épaisseur donnée."""
    import bmesh
    bm = bmesh.new()
    haut = [bm.verts.new(p) for p in coins]
    a, b, d = Vector(coins[0]), Vector(coins[1]), Vector(coins[3])
    n = (b - a).cross(d - a).normalized() * epaisseur
    bas = [bm.verts.new(Vector(p) - n) for p in coins]
    bm.faces.new(haut)
    bm.faces.new(list(reversed(bas)))
    for i in range(4):
        j = (i + 1) % 4
        bm.faces.new((haut[i], bas[i], bas[j], haut[j]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = c.objet(nom, bm)
    ob["couleur"] = couleur
    return ob


ALU = (0.62, 0.63, 0.62)
CELLULES = (0.07, 0.10, 0.22)


def panneau():
    """Un panneau solaire de 1,7 m sur 1 m, incliné vers l'avant (+x) sur
    son cadre, et son coffre de batteries."""
    bas, haut = (0.42, 0.62), (-0.42, 1.28)  # (x, z) du bord bas et du bord haut
    quad("cadre", [(bas[0], -0.86, bas[1]), (bas[0], 0.86, bas[1]), (haut[0], 0.86, haut[1]), (haut[0], -0.86, haut[1])], 0.04, ALU)
    for k in range(3):
        y0 = -0.82 + k * 0.553
        quad(f"cellules{k}", [(bas[0] - 0.03, y0, bas[1] + 0.03), (bas[0] - 0.03, y0 + 0.53, bas[1] + 0.03),
                              (haut[0] + 0.03, y0 + 0.53, haut[1] - 0.02), (haut[0] + 0.03, y0, haut[1] - 0.02)], 0.01, CELLULES)
    for y in (-0.75, 0.75):
        c.cylindre(f"pied-av{y}", (bas[0] - 0.02, y, 0), (bas[0] - 0.02, y, bas[1] - 0.02), 0.025, ALU, cotes=6)
        c.cylindre(f"pied-ar{y}", (haut[0] + 0.03, y, 0), (haut[0] + 0.03, y, haut[1] - 0.03), 0.025, ALU, cotes=6)
        c.cylindre(f"jambe{y}", (bas[0] - 0.02, y, 0.05), (haut[0] + 0.03, y, 0.05), 0.02, ALU, cotes=6)
    c.pave("coffre", (-0.1, 0, 0.17), (0.4, 0.5, 0.34), OLIVE, 0.02)
    c.cylindre("cable", (-0.1, 0.2, 0.3), (-0.3, 0.6, 1.0), 0.012, NOIR, cotes=5)


def parabole():
    """Une parabole de 1 m sur son poteau, tournée vers l'avant (+x) et un
    peu vers le ciel, avec le bras de sa tête de réception."""
    c.cylindre("poteau", (-0.15, 0, 0), (-0.15, 0, 1.5), 0.04, JANTE, cotes=8)
    c.pave("socle", (-0.15, 0, 0.1), (0.5, 0.5, 0.2), (0.45, 0.44, 0.42), 0.02)
    centre, normale = Vector((0.0, 0, 1.55)), Vector((math.cos(0.35), 0, math.sin(0.35)))
    c.cylindre("coque", centre - normale * 0.12, centre + normale * 0.06, 0.08, (0.86, 0.86, 0.83), cotes=20, rayon_b=0.52)
    c.cylindre("dos", centre - normale * 0.12, centre - normale * 0.2, 0.08, JANTE, cotes=8)
    foyer = centre + normale * 0.42
    bas = centre + normale * 0.06 - Vector((-math.sin(0.35), 0, math.cos(0.35))) * 0.5
    c.cylindre("bras", bas, foyer, 0.015, JANTE, cotes=6)
    c.boule("tete", foyer, 0.05, NOIR)


def relais():
    """Le relais : un mât en treillis de 6 m, le boîtier radio fixé à 2 m,
    côté avant (+x), son antenne fouet et une antenne directive en haut."""
    r = 0.22
    pieds = [(r * math.cos(a), r * math.sin(a)) for a in (0, 2 * math.pi / 3, 4 * math.pi / 3)]
    for k, (x, y) in enumerate(pieds):
        c.cylindre(f"montant{k}", (x, y, 0), (x, y, 6.0), 0.022, JANTE, cotes=6)
    for n in range(12):
        z0, z1 = n * 0.5, n * 0.5 + 0.5
        for k in range(3):
            a, b = pieds[k], pieds[(k + 1) % 3]
            c.cylindre(f"croix{n}{k}", (a[0], a[1], z0), (b[0], b[1], z1), 0.01, JANTE, cotes=4)
    c.pave("dalle", (0, 0, 0.08), (0.7, 0.7, 0.16), (0.5, 0.49, 0.46), 0.02)
    c.pave("boitier", (0.38, 0, 2.05), (0.3, 0.4, 0.5), OLIVE, 0.02)
    c.pave("porte", (0.535, 0, 2.05), (0.01, 0.34, 0.42), c.teinte(OLIVE, 0.8))
    c.pave("voyant", (0.545, 0.12, 2.24), (0.01, 0.04, 0.04), ROUGE)
    c.cylindre("gaine", (0.38, 0, 2.3), (0.1, 0, 5.8), 0.015, NOIR, cotes=5)
    c.cylindre("fouet", (0, 0, 6.0), (0, 0, 6.4), 0.015, NOIR, cotes=6, rayon_b=0.006)
    c.cylindre("bome", (0.1, 0, 5.8), (0.9, 0, 5.8), 0.015, JANTE, cotes=6)
    for k in range(5):
        x = 0.15 + k * 0.18
        c.cylindre(f"brin{k}", (x, -0.3 + 0.03 * k, 5.8), (x, 0.3 - 0.03 * k, 5.8), 0.008, JANTE, cotes=4)


def projecteur():
    """Un projecteur de chantier sur son mât à trois pieds, tourné vers
    l'avant (+x), à 3,3 m ; son câble descend vers le générateur."""
    for k in range(3):
        a = k * 2 * math.pi / 3 + math.pi / 3
        c.cylindre(f"pied{k}", (0.32 * math.cos(a), 0.32 * math.sin(a), 0), (0, 0, 1.2), 0.018, NOIR, cotes=6)
    c.cylindre("mat", (0, 0, 0), (0, 0, 3.15), 0.025, JANTE, cotes=8)
    c.pave("etrier", (0, 0, 3.2), (0.06, 0.46, 0.06), NOIR)
    c.pave("tete", (0.02, 0, 3.3), (0.22, 0.4, 0.3), (0.72, 0.6, 0.12), 0.02)
    c.pave("vitre", (0.135, 0, 3.3), (0.01, 0.34, 0.24), (0.95, 0.92, 0.78))
    c.pave("ailettes", (-0.1, 0, 3.3), (0.04, 0.36, 0.26), NOIR)
    c.cylindre("cable", (-0.1, 0, 3.2), (-0.03, 0, 0.6), 0.01, NOIR, cotes=5)
    c.cylindre("cable-sol", (-0.03, 0, 0.6), (-1.4, 0.3, 0.01), 0.01, NOIR, cotes=5)


def mitrailleuse():
    """Une mitrailleuse lourde sur son affût trépied bas, le canon vers
    l'avant (+x), et son caisson de bandes."""
    arme = (0.16, 0.17, 0.15)
    for k, (x, y) in enumerate(((0.75, 0.0), (-0.55, 0.55), (-0.55, -0.55))):
        c.cylindre(f"pied{k}", (x, y, 0.02), (0.0, 0, 0.5), 0.03, OLIVE, cotes=6)
    c.cylindre("pivot", (0, 0, 0.45), (0, 0, 0.62), 0.05, NOIR, cotes=8)
    c.pave("boitier", (-0.15, 0, 0.72), (0.62, 0.2, 0.2), arme, 0.02)
    c.pave("couvercle", (-0.1, 0, 0.84), (0.4, 0.18, 0.04), arme)
    c.cylindre("canon", (0.16, 0, 0.74), (1.1, 0, 0.74), 0.035, arme, cotes=10)
    c.cylindre("radiateur", (0.2, 0, 0.74), (0.55, 0, 0.74), 0.055, arme, cotes=10)
    c.cylindre("frein", (1.1, 0, 0.74), (1.2, 0, 0.74), 0.05, arme, cotes=8)
    for y in (-0.08, 0.08):
        c.cylindre(f"poignee{y}", (-0.48, y, 0.72), (-0.6, y, 0.72), 0.02, arme, cotes=6)
    c.cylindre("hausse", (-0.05, 0, 0.84), (-0.05, 0, 0.95), 0.01, arme, cotes=4)
    c.pave("caisson", (-0.15, 0.28, 0.12), (0.3, 0.14, 0.22), OLIVE, 0.01)
    c.cylindre("bande", (-0.12, 0.22, 0.24), (-0.12, 0.1, 0.72), 0.02, JAUNE, cotes=5)
    # Un muret de sacs devant.
    for k in range(4):
        c.sac(f"sac{k}", (0.62, -0.45 + k * 0.3, 0.12), 0.42, 0.26, 0.2, 90, (0.55, 0.5, 0.38), k)


def camion():
    """Un camion du convoi : cabine blanche, caisse bâchée avec une bande
    bleue, trois essieux."""
    c.pave("chassis", (0, 0, 0.85), (7.0, 2.2, 0.35), (0.15, 0.15, 0.15), 0.03)
    c.pave("cabine", (2.75, 0, 1.75), (1.5, 2.3, 1.6), BACHE, 0.08)
    c.pave("pare-brise", (3.51, 0, 2.05), (0.02, 2.0, 0.7), VITRE)
    c.pave("caisse", (-0.85, 0, 2.15), (5.1, 2.45, 2.25), BACHE, 0.06)["trame"] = 0.05
    c.pave("bande", (-0.85, 0, 1.75), (5.12, 2.47, 0.3), BLEU_ONG)
    c.pave("pare-chocs", (3.55, 0, 0.8), (0.12, 2.35, 0.22), JANTE, 0.02)
    for s in (-1, 1):
        for x in (2.6, -1.6, -2.9):
            roue(f"roue{s}{x}", x, s * 1.0, 0.5, 0.32)
        c.pave(f"phare{s}", (3.52, s * 0.85, 1.15), (0.03, 0.25, 0.15), (0.8, 0.78, 0.7))


def _aplatir(ob, centre, sx, sy, sz=1.0):
    """Écrase un objet autour de centre : une forme tournée, ronde, devient
    plus large que profonde, comme un torse."""
    c0 = Vector(centre)
    ob.data.transform(Matrix.Translation(c0) @ Matrix.Diagonal((sx, sy, sz, 1)) @ Matrix.Translation(-c0))
    return ob


def ovoide(nom, centre, rayons, couleur):
    """Une boule étirée selon ses trois rayons."""
    ob = c.boule(nom, centre, 1.0, couleur)
    c0 = Vector(centre)
    ob.data.transform(Matrix.Translation(c0) @ Matrix.Diagonal((*rayons, 1)) @ Matrix.Translation(-c0))
    return ob


def kalachnikov(repere, origine):
    """Une kalachnikov le long de x local (bouche vers +x), posée par la
    matrice repere en origine : crosse et garde-main en bois, boîte et
    chargeur courbe en acier, tube d'emprunt, canon et guidon."""
    BOIS_AK = (0.32, 0.17, 0.08)
    ACIER = (0.11, 0.11, 0.11)
    obs = [
        c.profile("ak-crosse", [(-0.36, -0.1, -0.035, 0.018), (-0.12, -0.03, 0.012, 0.016)], BOIS_AK, 0.4),
        c.profile("ak-poignee", [(-0.06, -0.03, -0.01, 0.014), (-0.1, -0.13, -0.1, 0.013)], BOIS_AK, 0.4),
        c.profile("ak-boite", [(-0.12, -0.035, 0.022, 0.016), (0.12, -0.035, 0.026, 0.016)], ACIER, 0.5),
        c.profile("ak-chargeur", [(0.0, -0.035, -0.03, 0.012), (0.04, -0.2, -0.16, 0.012), (0.09, -0.2, -0.17, 0.012)], ACIER, 0.4),
        c.profile("ak-garde-main", [(0.12, -0.025, 0.018, 0.017), (0.3, -0.02, 0.015, 0.015)], BOIS_AK, 0.45),
        c.cylindre("ak-emprunt", (0.12, 0, 0.027), (0.34, 0, 0.027), 0.009, ACIER, 8),
        c.cylindre("ak-canon", (0.12, 0, 0), (0.5, 0, 0), 0.008, ACIER, 8),
        c.pave("ak-guidon", (0.46, 0, 0.022), (0.02, 0.012, 0.04), ACIER),
    ]
    m = Matrix.Translation(Vector(origine)) @ repere.to_4x4()
    for o in obs:
        o.data.transform(m)


def homme(chemise, gilet, pantalon, bonnet):
    """Un homme du barrage, debout : shalwar kameez, gilet, pakol, et une
    kalachnikov en bandoulière dans le dos. Il regarde +x. Les vêtements
    sont tournés puis aplatis : plus larges que profonds, comme un corps."""
    BARBE = (0.07, 0.06, 0.05)
    CUIR = (0.18, 0.12, 0.07)
    larg, prof = 1.15, 0.62  # le torse, aplati
    for s in (-1, 1):
        y = s * 0.1
        c.pave(f"chaussure{s}", (0.045, y, 0.045), (0.25, 0.1, 0.09), NOIR, 0.03)
        # Le shalwar, ample, froncé à la cheville.
        # Il s'arrête sous la kameez sans l'effleurer : ce qu'il toucherait
        # serait noirci par l'éclairage cuit.
        c.tour(f"jambe{s}", (0, y, 0.08), (0, y, 1.0), [
            (0, 0.05), (0.03, 0.058), (0.2, 0.085), (0.45, 0.095), (0.6, 0.06)], pantalon, 12)
        # Le bras, plié au coude, la manche large et le poignet.
        epaule, coude, poignet = Vector((0, s * 0.215, 1.40)), Vector((0.02, s * 0.255, 1.13)), Vector((0.08, s * 0.245, 0.9))
        # Les deux manches se referment l'une dans l'autre au coude.
        c.tour(f"bras{s}", epaule, coude, [(0, 0.06), (0.27, 0.052), (0.3, 0.03)], chemise, 10)
        c.tour(f"avant-bras{s}", coude, poignet, [(-0.03, 0.03), (0.0, 0.052), (0.2, 0.048), (0.24, 0.04)], chemise, 10)
        ovoide(f"main{s}", poignet + Vector((0.008, 0, -0.06)), (0.03, 0.022, 0.05), PEAU)
        ovoide(f"oreille{s}", (0.0, s * 0.082, 1.62), (0.018, 0.01, 0.028), PEAU)
        ovoide(f"oeil{s}", (0.083, s * 0.033, 1.64), (0.006, 0.012, 0.007), BARBE)
    # La kameez, évasée jusqu'aux genoux, puis le gilet par-dessus.
    _aplatir(c.tour("kameez", (0, 0, 0.55), (0, 0, 2), [
        (0, 0.215), (0.1, 0.205), (0.3, 0.186), (0.36, 0.181), (0.4, 0.178), (0.55, 0.185), (0.75, 0.2), (0.86, 0.192), (0.92, 0.125), (0.96, 0.06)],
        chemise, 20), (0, 0, 0), prof, larg)
    _aplatir(c.tour("gilet", (0, 0, 0.92), (0, 0, 2), [
        (0, 0.193), (0.03, 0.19), (0.38, 0.212), (0.48, 0.205), (0.53, 0.14)], gilet, 20), (0, 0, 0), prof, larg)
    # Le gilet est ouvert devant : la chemise se voit entre ses pans.
    c.cylindre("plastron", (0.108, 0, 0.94), (0.124, 0, 1.36), 0.036, chemise, 8)
    c.cylindre("cou", (0, 0, 1.46), (0, 0, 1.56), 0.05, PEAU, cotes=10)
    ovoide("tete", (0.01, 0, 1.62), (0.095, 0.08, 0.105), PEAU)
    c.tour("nez", (0.09, 0, 1.625), (1, 0, 1.6), [(0, 0.016), (0.022, 0.006)], PEAU, 8)
    ovoide("barbe", (0.04, 0, 1.545), (0.06, 0.072, 0.055), BARBE)
    ovoide("moustache", (0.088, 0, 1.592), (0.012, 0.03, 0.008), BARBE)
    # Le pakol : le bord roulé, puis le dessus plat qui déborde un peu.
    _aplatir(c.tour("pakol", (0, 0, 1.66), (0, 0, 2), [
        (0, 0.098), (0.006, 0.108), (0.035, 0.112), (0.05, 0.106), (0.052, 0.1),
        (0.07, 0.114), (0.088, 0.108), (0.1, 0.0)], bonnet, 18), (0, 0, 0), 0.94, 1.0)
    # La bretelle, en travers de la poitrine, de l'épaule gauche à la
    # hanche droite, collée au gilet.
    pts = []
    for k in range(5):
        t = k / 4
        y = 0.18 - 0.36 * t
        z = 1.43 - 0.45 * t
        x = 0.212 * prof * math.sqrt(max(0.0, 1 - (y / (0.212 * larg)) ** 2)) + 0.012
        pts.append(Vector((x, y, z)))
    for k, (a, b) in enumerate(zip(pts, pts[1:])):
        c.cylindre(f"bretelle{k}", a, b, 0.011, CUIR, 6)
    # La kalachnikov dans le dos, en travers, la bouche en haut à droite.
    axe = Vector((0.03, -0.36, 0.6)).normalized()
    haut = Vector((-1, 0, 0))
    cote = axe.cross(haut)
    kalachnikov(Matrix((axe, cote, haut)).transposed(), (-0.17, 0.02, 1.22))


MODELES = [
    ("pickup-1", pickup, 0.4, 3.5),
    ("radio-1", radio, 0.15, 1.2),
    ("generateur-1", generateur, 0.15, 1.0),
    ("fut-1", lambda: fut((0.14, 0.27, 0.48)), 0.2, 1.0),
    ("fut-2", lambda: fut((0.46, 0.22, 0.1)), 0.2, 1.0),
    ("camion-1", camion, 0.5, 5.5),
    ("abri-1", abri, 0.3, 3.0),
    ("tente-1", tente, 0.3, 3.0),
    ("panneau-1", panneau, 0.25, 1.8),
    ("parabole-1", parabole, 0.2, 1.8),
    ("relais-1", relais, 0.2, 5.0),
    ("projecteur-1", projecteur, 0.2, 3.5),
    ("mitrailleuse-1", mitrailleuse, 0.25, 2.0),
    ("homme-1", lambda: homme((0.55, 0.5, 0.42), (0.2, 0.22, 0.16), (0.5, 0.46, 0.38), (0.45, 0.4, 0.32)), 0.3, 1.4),
    ("homme-2", lambda: homme((0.3, 0.3, 0.32), (0.12, 0.1, 0.08), (0.28, 0.28, 0.3), (0.2, 0.18, 0.15)), 0.3, 1.4),
]


def main():
    args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
    if not args:
        sys.exit("usage : blender -b --factory-startup -P blender/col.py -- dossier [dossier_apercus]")
    for k, (nom, faire, ombre, d) in enumerate(MODELES):
        c.scene_vide(k + 1)
        faire()
        vue = None
        if len(args) > 1:
            vue = (os.path.join(args[1], f"{nom}.png"), Vector((d * 1.4, -d * 1.1, d * 0.8)), Vector((0, 0, d * 0.25)))
        c.exporter(os.path.join(args[0], f"{nom}.glb"), ombre_sol=ombre, vue=vue)


if __name__ == "__main__":  # importé, il ne fait que définir les modèles
    main()
