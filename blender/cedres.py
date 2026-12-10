"""Les cèdres de l'Himalaya (Cedrus deodara), le cèdre des montagnes
d'Afghanistan : un fût droit, des étages de branches plats et étalés, aux
bouts qui retombent, de plus en plus courts vers la cime, qui penche.

    blender -b --factory-startup -P blender/cedres.py -- dossier [dossier_apercus]

Trois variantes, chacune sèche et enneigée (cedre-1.glb, cedre-1-neige.glb…).
Un arbre de référence fait 20 m de haut et 3,5 m de rayon de couronne ; le
jeu met chaque arbre à l'échelle de sa hauteur et de sa couronne. L'origine
est au pied du tronc."""

import math
import os
import random
import sys

import bmesh
from mathutils import Vector, noise

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

H, R = 20.0, 3.5
ECORCE = (0.30, 0.22, 0.16)
AIGUILLES = (0.16, 0.24, 0.17)


def branche(nom, z, angle, longueur, largeur, epaisseur, chute, couleur, graine):
    """Une branche : une galette allongée qui part du tronc vers angle, plate
    dessus, et dont le bout retombe."""
    bm = bmesh.new()
    d = Vector((math.cos(angle), math.sin(angle), 0))
    perp = Vector((-d.y, d.x, 0))
    centre = d * longueur * 0.55

    def hauteur(p):
        return z - chute * (p.length / longueur) ** 2

    n = 9
    bord = []
    for i in range(n):
        t = 2 * math.pi * i / n
        p = centre + d * math.cos(t) * longueur * 0.5 + perp * math.sin(t) * largeur * 0.5
        p *= 1 + 0.12 * noise.noise(Vector((p.x * 0.7, p.y * 0.7, graine)))
        bord.append(bm.verts.new((p.x, p.y, hauteur(p))))
    dessus = bm.verts.new((centre.x, centre.y, hauteur(centre) + epaisseur * 0.5))
    dessous = bm.verts.new((centre.x, centre.y, hauteur(centre) - epaisseur * 0.5))
    for i in range(n):
        k = (i + 1) % n
        bm.faces.new((dessus, bord[i], bord[k]))
        bm.faces.new((dessous, bord[k], bord[i]))
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = c.objet(nom, bm)
    ob["couleur"] = couleur
    ob["trame"] = 0.12
    ob["graine"] = graine
    ob["enneigeable"] = True
    return ob


def cedre(graine):
    random.seed(graine)
    c.cylindre("fut", (0, 0, 0), (0, 0, H * 0.93), 0.32, ECORCE, 8, rayon_b=0.05)
    etages = 14
    for k in range(etages):
        t = k / etages
        rayon = R * (1 - t) ** 0.85 * random.uniform(0.85, 1.12) + 0.3
        nb = 5 if t < 0.5 else 4
        tour = random.uniform(0, 2 * math.pi)
        for b in range(nb):
            z = H * (0.13 + 0.80 * t) + random.uniform(-0.35, 0.35)
            a = tour + 2 * math.pi * b / nb + random.uniform(-0.3, 0.3)
            longueur = rayon * random.uniform(0.85, 1.1)
            branche(f"branche{k}-{b}", z, a, longueur, longueur * random.uniform(0.75, 1.0),
                    0.3 + 0.3 * (1 - t), 0.3 + 0.8 * longueur / R,
                    c.teinte(AIGUILLES, random.uniform(0.85, 1.15)), graine * 31 + k * 7 + b)
    pointe = Vector((0.5, 0.15, H))
    c.cylindre("cime", (0, 0, H * 0.88), pointe, 0.25, c.teinte(AIGUILLES, 0.95), 6, rayon_b=0.02)["enneigeable"] = True


args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/cedres.py -- dossier [dossier_apercus]")
for v in (1, 2, 3):
    for neige in (False, True):
        c.scene_vide()
        cedre(v)
        nom = f"cedre-{v}" + ("-neige" if neige else "")
        vue = None
        if len(args) > 1:
            vue = (os.path.join(args[1], nom + ".png"), Vector((24, -26, 9)), Vector((0, 0, 9)))
        c.exporter(os.path.join(args[0], nom + ".glb"), vue=vue, neige=neige)
