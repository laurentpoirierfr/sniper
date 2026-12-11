"""Les montagnes du fond : une carte du relief, sculptée par le bruit
fractal « en crêtes » de Blender puis creusée par l'érosion.

    blender -b --factory-startup -P blender/montagnes.py -- dossier [apercu.png]

Écrit montagnes.png : 512 × 512 mailles de 20 m (10,24 km de côté, centré
sur le stand, le nord vers le bas de l'image, l'est vers la droite), en
niveaux de gris sur 16 bits, de 0 (le plus bas) à 1 (le plus haut). Le
jeu l'étire à la hauteur voulue et l'écarte de la vallée de chaque stand.
Écrit aussi eboulis.png, sur 8 bits : où l'eau a déposé ce qu'elle a
arraché, les cônes d'éboulis au pied des ravines.

L'érosion fait couler des gouttes sur le relief : chacune arrache de la
roche là où elle prend de la vitesse et la dépose là où elle ralentit.
Les ravines se creusent, les crêtes s'affinent, les pieds s'adoucissent."""

import math
import os
import random
import struct
import sys
import zlib

import bpy
from mathutils import Vector, noise

N = 512
MAILLE = 20.0  # m
AMPLITUDE = 1500.0  # m, pour régler l'érosion en mètres

args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/montagnes.py -- dossier [apercu.png]")


def relief():
    """Le relief brut : des massifs (bruit lent), hérissés de crêtes
    (multifractale en crêtes), le tout un peu tordu pour ne pas suivre la
    grille du bruit."""
    noise.seed_set(7)
    h = [0.0] * (N * N)
    for i in range(N):
        for j in range(N):
            x, y = i * MAILLE / 3200, j * MAILLE / 3200
            p = Vector((x, y, 0.3))
            tord = noise.noise_vector(p * 0.7 + Vector((5.2, 1.3, 0)), noise_basis="PERLIN_ORIGINAL")
            q = p + tord * 0.35
            massif = 0.5 + 0.5 * noise.noise(q * 0.45, noise_basis="PERLIN_ORIGINAL")
            cretes = noise.ridged_multi_fractal(q, 0.95, 2.1, 7, 1.0, 2.2, noise_basis="PERLIN_ORIGINAL")
            h[i * N + j] = massif * 0.55 + massif * cretes * 0.38
    return normaliser(h)


def normaliser(h):
    bas, haut = min(h), max(h)
    return [(v - bas) / (haut - bas) * AMPLITUDE for v in h]


def eroder(h, gouttes, graine):
    """Érosion par gouttes : chacune suit la pente, emporte de la roche tant
    qu'elle accélère et peut en porter, la dépose quand elle ralentit."""
    rnd = random.Random(graine)
    depot = [0.0] * (N * N)
    inertie, capacite, mini, arrache, pose, evap, g = 0.08, 6.0, 0.02, 0.35, 0.25, 0.03, 9.0

    def hauteur_pente(x, y):
        i, j = int(x), int(y)
        u, v = x - i, y - j
        k = i * N + j
        a, b, c, d = h[k], h[k + N], h[k + 1], h[k + N + 1]
        gx = (b - a) * (1 - v) + (d - c) * v
        gy = (c - a) * (1 - u) + (d - b) * u
        return a * (1 - u) * (1 - v) + b * u * (1 - v) + c * (1 - u) * v + d * u * v, gx, gy

    for _ in range(gouttes):
        x, y = rnd.uniform(1, N - 2), rnd.uniform(1, N - 2)
        dx = dy = 0.0
        vitesse, eau, charge = 1.0, 1.0, 0.0
        for _ in range(48):
            i, j = int(x), int(y)
            u, v = x - i, y - j
            hz, gx, gy = hauteur_pente(x, y)
            dx = dx * inertie - gx * (1 - inertie)
            dy = dy * inertie - gy * (1 - inertie)
            n = math.hypot(dx, dy)
            if n < 1e-9:
                break
            dx, dy = dx / n, dy / n
            nx, ny = x + dx, y + dy
            if not (1 <= nx < N - 2 and 1 <= ny < N - 2):
                break
            dh = hauteur_pente(nx, ny)[0] - hz
            cap = max(-dh * vitesse * eau * capacite, mini)
            k = i * N + j
            poids = ((k, (1 - u) * (1 - v)), (k + N, u * (1 - v)), (k + 1, (1 - u) * v), (k + N + 1, u * v))
            if charge > cap or dh > 0:
                q = min(dh, charge) if dh > 0 else (charge - cap) * pose
                charge -= q
                for kk, w in poids:
                    h[kk] += q * w
                    depot[kk] += q * w
            else:
                q = min((cap - charge) * arrache, -dh)
                charge += q
                for kk, w in poids:
                    h[kk] -= q * w
            vitesse = math.sqrt(max(0.0, vitesse * vitesse - dh * g / MAILLE))
            eau *= 1 - evap
            x, y = nx, ny
    return h, depot


def adoucir(h, passes):
    """Un lissage léger : l'érosion par coins laisse de petits creux."""
    for _ in range(passes):
        s = h[:]
        for i in range(1, N - 1):
            for j in range(1, N - 1):
                k = i * N + j
                s[k] = 0.6 * h[k] + 0.1 * (h[k - 1] + h[k + 1] + h[k - N] + h[k + N])
        h = s
    return h


def ecrire(chemin, valeurs, profondeur):
    """Une image PNG en niveaux de gris, écrite octet par octet : les
    valeurs exactes, sans les conversions de couleur de Blender. La ligne i
    de la carte est la ligne i de l'image, en partant du haut."""
    octets = profondeur // 8
    plus = (1 << profondeur) - 1
    brut = bytearray()
    for i in range(N):
        brut.append(0)  # pas de filtre
        for j in range(N):
            q = round(min(1.0, max(0.0, valeurs[i * N + j])) * plus)
            brut += q.to_bytes(octets, "big")

    def bloc(type_, donnees):
        return (struct.pack(">I", len(donnees)) + type_ + donnees
                + struct.pack(">I", zlib.crc32(type_ + donnees) & 0xFFFFFFFF))

    with open(chemin, "wb") as f:
        f.write(b"\x89PNG\r\n\x1a\n")
        f.write(bloc(b"IHDR", struct.pack(">IIBBBBB", N, N, profondeur, 0, 0, 0, 0)))
        f.write(bloc(b"IDAT", zlib.compress(bytes(brut), 9)))
        f.write(bloc(b"IEND", b""))


def ombrage(h):
    """Un aperçu en relief ombré, le soleil au sud-est."""
    sx, sy, sz = -0.54, 0.54, 0.64  # vers le soleil, en (i = nord, j = est)
    out = [0.0] * (N * N)
    for i in range(1, N - 1):
        for j in range(1, N - 1):
            k = i * N + j
            gx = (h[k + N] - h[k - N]) / (2 * MAILLE)
            gy = (h[k + 1] - h[k - 1]) / (2 * MAILLE)
            n = math.sqrt(gx * gx + gy * gy + 1)
            out[k] = max(0.0, (-gx * sx - gy * sy + sz) / n) * 0.8 + h[k] / AMPLITUDE * 0.2
    return out


bpy.ops.wm.read_factory_settings(use_empty=True)
h = relief()
h, depot = eroder(h, 70000, 11)
h = adoucir(h, 2)
bas, haut = min(h), max(h)
carte = [(v - bas) / (haut - bas) for v in h]
dmax = sorted(depot)[int(0.995 * len(depot))] or 1.0
eboulis = [min(1.0, d / dmax) for d in depot]
ecrire(os.path.join(args[0], "montagnes.png"), carte, 16)
ecrire(os.path.join(args[0], "eboulis.png"), eboulis, 8)
print(f"montagnes.png : {N}×{N}, dénivelé {haut - bas:.0f} m")
if len(args) > 1:
    ecrire(args[1], ombrage(h), 8)
