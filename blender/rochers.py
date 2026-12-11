"""Les rochers : des blocs de pierre éclatée, aux faces planes et aux
arêtes émoussées, du gris ocre des montagnes afghanes.

    blender -b --factory-startup -P blender/rochers.py -- dossier [dossier_apercus]

Quatre variantes, chacune sèche et enneigée (rocher-1.glb, rocher-1-neige.glb…),
de rayon 1 autour de l'origine : le jeu met chaque rocher à l'échelle de
son rayon et de son aplatissement, et en enterre le bas."""

import math
import os
import random
import sys

import bmesh
from mathutils import Vector, noise

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

PIERRE = (0.40, 0.36, 0.31)


def rocher(graine):
    random.seed(graine)
    bm = bmesh.new()
    bmesh.ops.create_cube(bm, size=2.0)
    bmesh.ops.subdivide_edges(bm, edges=list(bm.edges), cuts=6, use_grid_fill=True)
    decal = Vector((graine * 3.1, graine * 1.7, 0))
    for v in bm.verts:
        p = v.co.normalized()
        # Bosses à plusieurs échelles.
        b = 0.22 * noise.noise(p * 1.3 + decal) + 0.08 * noise.noise(p * 3.5 + decal) + 0.03 * noise.noise(p * 9 + decal)
        v.co = p * (1 + b)
    # Plans de fracture : ce qui dépasse est rabattu sur le plan.
    for _ in range(10):
        n = Vector((random.uniform(-1, 1), random.uniform(-1, 1), random.uniform(-0.3, 1))).normalized()
        o = random.uniform(0.5, 0.8)
        for v in bm.verts:
            d = v.co.dot(n)
            if d > o:
                v.co -= n * (d - o)
    # Normalise au rayon 1.
    m = max(v.co.length for v in bm.verts)
    for v in bm.verts:
        v.co /= m
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    ob = c.objet("rocher", bm)
    ob["couleur"] = c.teinte(PIERRE, random.uniform(0.9, 1.08))
    ob["trame"] = 0.16
    ob["strates"] = 0.12
    ob["graine"] = graine
    ob["enneigeable"] = True


args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/rochers.py -- dossier [dossier_apercus]")
for v in (1, 2, 3, 4):
    for neige in (False, True):
        c.scene_vide()
        rocher(v)
        nom = f"rocher-{v}" + ("-neige" if neige else "")
        vue = None
        if len(args) > 1:
            vue = (os.path.join(args[1], nom + ".png"), Vector((2.6, -3.2, 1.8)), Vector((0, 0, 0)))
        c.exporter(os.path.join(args[0], nom + ".glb"), vue=vue, neige=neige, ombre_sol=0)
