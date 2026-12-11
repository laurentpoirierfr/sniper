"""Le poste de tir : la table en planches, les sacs de sable qui portent
l'arme, la caisse de munitions, le carnet, et un muret de sacs de chaque
côté. L'origine est au sol, à l'aplomb de l'œil du tireur."""

import os
import random
import sys

sys.path.insert(0, os.path.dirname(__file__))
import commun as c  # noqa: E402

BOIS = (0.48, 0.36, 0.23)
BOIS_SOMBRE = (0.36, 0.26, 0.16)
JUTE = (0.62, 0.53, 0.36)
KAKI = (0.36, 0.38, 0.24)
METAL = (0.28, 0.28, 0.27)
CUIR = (0.30, 0.17, 0.10)
LAITON = (0.78, 0.62, 0.30)

c.scene_vide(graine=7)

# La table : plateau à 0,85 m, 0,9 m de profondeur sur 1,4 m de large,
# centré 0,55 m devant l'œil, comme la table du jeu.
X, H, PROF, LARG = 0.55, 0.85, 0.9, 1.4
n = 6
for i in range(n):
    y = -LARG / 2 + (i + 0.5) * LARG / n
    t = c.pave(f"planche{i}", (X, y, H - 0.03), (PROF + 0.04, LARG / n - 0.012, 0.045),
               c.teinte(BOIS, random.uniform(0.88, 1.1)), biseau=0.004)
    t["veine"] = 0.06
for dx in (-0.38, 0.38):
    for dy in (-0.62, 0.62):
        c.pave("pied", (X + dx, dy, (H - 0.06) / 2), (0.07, 0.07, H - 0.06), BOIS_SOMBRE, biseau=0.005)
    c.pave("traverse", (X + dx, 0, 0.18), (0.04, 1.24, 0.06), BOIS_SOMBRE)
for dy in (-0.62, 0.62):
    c.pave("ceinture", (X, dy, H - 0.11), (0.72, 0.03, 0.08), BOIS_SOMBRE)
    c.pave("longeron", (X, dy, 0.18), (0.72, 0.04, 0.05), BOIS_SOMBRE)

# L'appui avant : deux sacs croisés, l'arme repose sur celui du dessus.
c.sac("appui1", (X + 0.3, 0, H - 0.01), 0.52, 0.3, 0.14, 90, JUTE, 1)
c.sac("appui2", (X + 0.3, 0, H + 0.115), 0.46, 0.26, 0.13, 3, JUTE, 2)
# L'appui arrière, sous la crosse : un petit sac.
c.sac("arriere", (0.12, -0.02, H - 0.01), 0.24, 0.16, 0.1, 8, KAKI, 3)

# La caisse de munitions, à gauche, avec sa poignée.
cx, cy = X - 0.08, 0.46
c.pave("caisse", (cx, cy, H + 0.07), (0.38, 0.24, 0.15), KAKI, biseau=0.006)
c.pave("couvercle", (cx, cy, H + 0.15), (0.40, 0.26, 0.02), tuple(v * 0.85 for v in KAKI), biseau=0.004)
c.cylindre("poignee", (cx - 0.07, cy, H + 0.175), (cx + 0.07, cy, H + 0.175), 0.008, METAL, cotes=6)

# Le carnet, à portée de main gauche, un peu de travers.
from mathutils import Matrix, Vector  # noqa: E402
carnet = c.pave("carnet", (0, 0, 0), (0.15, 0.21, 0.018), CUIR, biseau=0.003)
carnet.data.transform(Matrix.Rotation(0.35, 4, "Z"))
carnet.data.transform(Matrix.Translation(Vector((0.3, 0.36, H + 0.009))))

# Quelques douilles éjectées, à droite.
for i, (dx, dy, a) in enumerate([(0.25, -0.34, 0.3), (0.31, -0.41, 1.4), (0.2, -0.46, 2.2)]):
    d = Vector((0.051, 0, 0))
    d.rotate(Matrix.Rotation(a, 3, "Z"))
    p = Vector((dx, dy, H + 0.006))
    c.cylindre(f"douille{i}", p - d / 2, p + d / 2, 0.006, LAITON, cotes=8)

# Un muret de sacs de chaque côté du poste, sur deux rangs.
k = 10
for cote in (-1, 1):
    for rang in range(2):
        for i in range(4):
            x = -0.55 + i * 0.5 + (0.25 if rang else 0) + random.uniform(-0.03, 0.03)
            y = cote * (1.15 + random.uniform(-0.03, 0.03))
            col = c.teinte(JUTE if (i + rang) % 3 else KAKI, random.uniform(0.85, 1.08))
            c.sac(f"muret{k}", (x, y, rang * 0.13 - 0.01), 0.52, 0.32, 0.15, random.uniform(-6, 6), col, k)
            k += 1

c.exporter(c.sortie(), ombre_sol=0.25, vue=c.vue_demandee())
