"""L'image de garde : Lina allongée sur une crête, le Dragounov posé sur
son sac, en contre-jour devant les chaînes de montagnes au coucher du
soleil. Une silhouette : les formes simples suffisent.

    blender -b --factory-startup -P blender/garde.py -- dossier [pourcentage]

Écrit garde.jpg (1920×1080). Le sujet est dans le tiers droit : la page
des chapitres pose sa liste à gauche, sur le ciel et la vallée."""

import math
import os
import random
import sys

import bpy
from mathutils import Vector, noise

args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/garde.py -- dossier [pourcentage]")

# Le soleil, bas, en face, un peu à gauche du sujet.
SOLEIL_HAUTEUR = 2.4  # degrés
SOLEIL_AZIMUT = -1.0  # degrés, vers la gauche de l'image (+y)


def noeud(nt, type_, **reglages):
    n = nt.nodes.new(type_)
    for k, v in reglages.items():
        setattr(n, k, v)
    return n


def ciel(sc):
    w = bpy.data.worlds.new("ciel")
    sc.world = w
    w.use_nodes = True
    nt = w.node_tree
    sky = noeud(nt, "ShaderNodeTexSky", sky_type="MULTIPLE_SCATTERING")
    sky.sun_elevation = math.radians(SOLEIL_HAUTEUR)
    # À 90°, le soleil de la texture est en +x, où regarde la caméra ;
    # au-delà, il passe vers la gauche de l'image.
    sky.sun_rotation = math.radians(90 + SOLEIL_AZIMUT)
    sky.sun_disc = True
    sky.sun_size = math.radians(1.2)
    sky.altitude = 2000
    sky.air_density = 1.8
    sky.aerosol_density = 1.2
    nt.links.new(sky.outputs[0], nt.nodes["Background"].inputs[0])


def matiere(nom, couleur, emission=0.0):
    """Une surface mate ; avec emission, elle ne dépend plus de la lumière
    (les chaînes lointaines, que la brume éclaire)."""
    m = bpy.data.materials.new(nom)
    m.use_nodes = True
    nt = m.node_tree
    p = nt.nodes["Principled BSDF"]
    p.inputs["Base Color"].default_value = (*couleur, 1)
    p.inputs["Roughness"].default_value = 0.9
    if emission:
        p.inputs["Emission Color"].default_value = (*couleur, 1)
        p.inputs["Emission Strength"].default_value = emission
    return m


def noir(nom):
    """Le contre-jour : ce qui est devant le soleil n'est qu'une ombre."""
    m = bpy.data.materials.new(nom)
    m.use_nodes = True
    nt = m.node_tree
    nt.nodes.remove(nt.nodes["Principled BSDF"])
    em = nt.nodes.new("ShaderNodeEmission")
    em.inputs["Color"].default_value = (0.004, 0.0035, 0.004, 1)
    nt.links.new(em.outputs[0], nt.nodes["Material Output"].inputs["Surface"])
    return m


def objet(sc, nom, verts, faces, mat, lisse=False):
    me = bpy.data.meshes.new(nom)
    me.from_pydata(verts, [], faces)
    me.update()
    if lisse:
        for f in me.polygons:
            f.use_smooth = True
    me.materials.append(mat)
    ob = bpy.data.objects.new(nom, me)
    sc.collection.objects.link(ob)
    return ob


def chaine(sc, d, haut, couleur, emission, graine):
    """Une chaîne de montagnes à la distance d, comme un rideau dont le
    bord supérieur suit un bruit en crêtes."""
    n = 400
    larg = d * 1.6
    verts, faces = [], []
    for i in range(n + 1):
        y = -larg + 2 * larg * i / n
        p = Vector((graine * 17.3, y / (d * 0.35), 0))
        r = noise.ridged_multi_fractal(p, 0.9, 2.1, 5, 1.0, 2.0)
        h = haut * (0.35 + 0.35 * r + 0.25 * noise.noise(Vector((graine, y / (d * 0.9), 3))))
        x = d + 0.15 * d * noise.noise(Vector((graine + 5, y / d, 1)))
        verts += [(x, y, h - d * 0.004 * 0), (x, y, -d * 0.2)]
        if i:
            a = 2 * (i - 1)
            faces.append((a, a + 2, a + 3, a + 1))
    objet(sc, f"chaine-{d:.0f}", verts, faces, matiere(f"brume-{d:.0f}", couleur, emission))


def crete(sc):
    """La crête où Lina est couchée : un replat rocheux à 7 m de la
    caméra, qui tombe ensuite vers la vallée."""
    nx, ny = 120, 160
    verts, faces = [], []
    for i in range(nx + 1):
        x = -1 + 13 * i / nx
        for j in range(ny + 1):
            y = -12 + 24 * j / ny
            z = -0.03 - 0.07 * max(0.0, 7.6 - x)  # la crête descend vers la caméra
            if x > 8.3:
                z -= (x - 8.3) ** 1.6 * 0.9
            # Des blocs et des bosses, plus marqués loin du sujet.
            z += 0.12 * noise.noise(Vector((x * 0.8, y * 0.8, 0.5)))
            z += 0.25 * max(0.0, noise.noise(Vector((x * 0.35, y * 0.35, 2.5)))) * min(1.0, abs(y + 1.8) / 5) * min(1.0, abs(x - 7.4) / 4) * (y < -4.5 or y > 0.5)
            verts.append((x, y, z))
            if i and j:
                a = (i - 1) * (ny + 1) + j - 1
                faces.append((a, a + ny + 1, a + ny + 2, a + 1))
    objet(sc, "crete", verts, faces, noir("roche"), lisse=True)


def piece(sc, nom, mat, centre, taille, rot=(0, 0, 0), forme="cube"):
    if forme == "cube":
        bpy.ops.mesh.primitive_cube_add(size=1)
    elif forme == "cyl":
        bpy.ops.mesh.primitive_cylinder_add(vertices=16, radius=0.5, depth=1)
    else:
        bpy.ops.mesh.primitive_uv_sphere_add(segments=20, ring_count=12, radius=0.5)
        bpy.ops.object.shade_smooth()
    ob = bpy.context.active_object
    ob.name = nom
    ob.location = centre
    ob.scale = taille
    ob.rotation_euler = rot
    ob.data.materials.append(mat)
    return ob


def segment(sc, nom, mat, a, b, r):
    """Un membre : un cylindre arrondi de a à b."""
    a, b = Vector(a), Vector(b)
    d = b - a
    piece(sc, nom, mat, (a + b) / 2, (2 * r, 2 * r, d.length), d.to_track_quat("Z", "Y").to_euler(), "cyl")
    piece(sc, nom + "-a", mat, a, (2 * r,) * 3, forme="boule")
    piece(sc, nom + "-b", mat, b, (2 * r,) * 3, forme="boule")


def tireuse(sc):
    """Lina, couchée de profil sur le replat, tête vers la gauche de
    l'image, le Dragounov vers la vallée."""
    m = noir("silhouette")
    x, sol = 7.2, -0.03
    # Le corps : les jambes à droite, écartées, le buste, les épaules.
    segment(sc, "jambe-g", m, (x - 0.15, -3.55, sol + 0.09), (x - 0.05, -2.7, sol + 0.12), 0.075)
    segment(sc, "jambe-g2", m, (x - 0.05, -2.7, sol + 0.12), (x, -2.2, sol + 0.15), 0.09)
    segment(sc, "jambe-d", m, (x + 0.35, -3.45, sol + 0.08), (x + 0.15, -2.65, sol + 0.11), 0.075)
    segment(sc, "jambe-d2", m, (x + 0.15, -2.65, sol + 0.11), (x + 0.05, -2.2, sol + 0.15), 0.09)
    segment(sc, "bassin", m, (x, -2.25, sol + 0.16), (x, -1.95, sol + 0.17), 0.14)
    segment(sc, "buste", m, (x, -1.95, sol + 0.18), (x - 0.02, -1.45, sol + 0.24), 0.165)
    # La veste : les épaules et le bas du dos, moins réguliers qu'un tube.
    piece(sc, "epaules", m, (x, -1.55, sol + 0.25), (0.5, 0.36, 0.3), (0, 0.15, 0), "boule")
    piece(sc, "reins", m, (x, -2.05, sol + 0.19), (0.38, 0.4, 0.26), forme="boule")
    piece(sc, "capuche", m, (x + 0.02, -1.4, sol + 0.36), (0.22, 0.16, 0.14), (0.4, 0, 0), "boule")
    # Les chaussures.
    piece(sc, "botte-g", m, (x - 0.17, -3.66, sol + 0.1), (0.1, 0.26, 0.12), forme="boule")
    piece(sc, "botte-d", m, (x + 0.36, -3.56, sol + 0.09), (0.1, 0.26, 0.12), forme="boule")
    # La tête, joue contre la crosse, et le bonnet.
    piece(sc, "tete", m, (x + 0.02, -1.22, sol + 0.38), (0.2, 0.22, 0.21), forme="boule")
    piece(sc, "bonnet", m, (x + 0.02, -1.25, sol + 0.44), (0.21, 0.22, 0.15), forme="boule")
    segment(sc, "cou", m, (x, -1.42, sol + 0.29), (x + 0.02, -1.27, sol + 0.34), 0.06)
    # Le bras gauche, le coude au sol, la main sous le garde-main ; le
    # droit replié vers la poignée.
    segment(sc, "bras-g", m, (x - 0.15, -1.55, sol + 0.26), (x - 0.14, -1.3, sol + 0.05), 0.055)
    segment(sc, "avant-bras-g", m, (x - 0.14, -1.3, sol + 0.05), (x - 0.04, -0.98, sol + 0.29), 0.045)
    segment(sc, "bras-d", m, (x + 0.16, -1.55, sol + 0.26), (x + 0.18, -1.45, sol + 0.06), 0.055)
    segment(sc, "avant-bras-d", m, (x + 0.18, -1.45, sol + 0.06), (x + 0.05, -1.12, sol + 0.25), 0.045)
    # Le sac, sous le garde-main.
    piece(sc, "sac", m, (x, -0.68, sol + 0.13), (0.5, 0.32, 0.26), (0.05, 0, 0.15), "cube")
    piece(sc, "sac-haut", m, (x, -0.68, sol + 0.27), (0.48, 0.3, 0.12), (0.05, 0, 0.15), "boule")

    # Le Dragounov : de la crosse à la bouche, légèrement relevé.
    a = Vector((x + 0.03, -1.45, sol + 0.33))  # talon de crosse, à l'épaule
    pente = math.radians(2.5)
    dirv = Vector((0.04, math.cos(pente), math.sin(pente))).normalized()
    rot = dirv.to_track_quat("Z", "X").to_euler()

    def le_long(t, dz=0.0, dx=0.0):
        return a + dirv * t + Vector((dx, 0, dz))

    # Crosse squelette : un cadre, de profil.
    piece(sc, "crosse", m, le_long(0.17, -0.03), (0.035, 0.035, 0.34), rot, "cube")
    piece(sc, "crosse-bas", m, le_long(0.14, -0.11), (0.03, 0.03, 0.26), rot, "cube")
    piece(sc, "crosse-talon", m, le_long(0.02, -0.06), (0.04, 0.12, 0.04), rot, "cube")
    piece(sc, "poignee", m, le_long(0.36, -0.1), (0.03, 0.035, 0.1), rot, "cube")
    piece(sc, "boitier", m, le_long(0.47, 0.0), (0.05, 0.06, 0.26), rot, "cube")
    piece(sc, "chargeur", m, le_long(0.52, -0.1), (0.035, 0.04, 0.12), (rot.x + 0.25, rot.y, rot.z), "cube")
    piece(sc, "garde-main", m, le_long(0.74, 0.0), (0.06, 0.06, 0.3), rot, "cyl")
    piece(sc, "canon", m, le_long(1.08, 0.0), (0.022, 0.022, 0.42), rot, "cyl")
    piece(sc, "cache-flamme", m, le_long(1.3, 0.0), (0.03, 0.03, 0.08), rot, "cyl")
    # La PSO-1, montée à gauche, avec son pare-soleil.
    piece(sc, "lunette", m, le_long(0.47, 0.085, -0.03), (0.045, 0.045, 0.37), rot, "cyl")
    piece(sc, "pare-soleil", m, le_long(0.68, 0.085, -0.03), (0.055, 0.055, 0.08), rot, "cyl")
    piece(sc, "oculaire", m, le_long(0.27, 0.085, -0.03), (0.05, 0.05, 0.05), rot, "cyl")
    piece(sc, "tourelle", m, le_long(0.5, 0.125, -0.03), (0.035, 0.035, 0.04), rot, "cube")
    # Le cerf-volant de Bilal, très loin, petit losange au-dessus de la vallée.
    kv = [(400, 1.5, 62), (400, 0, 65), (400, -1.5, 62), (400, 0, 58.5)]
    objet(sc, "cerf-volant", kv, [(0, 1, 2, 3)], m)
    segment(sc, "ficelle", m, (400, 0, 58.5), (330, -20, -5), 0.03)


def herbes(sc):
    """Des touffes sèches sur le bord de la crête, contre le ciel."""
    m = noir("herbe")
    verts, faces = [], []
    alea = random.Random(3)
    k = 0
    while k < 46:
        # Par petits groupes, plus ou moins loin sur l'arête.
        yc = alea.uniform(-13, 9)
        if -4.4 < yc < 0.6:
            continue  # pas devant Lina
        k += 1
        for _ in range(alea.choice((1, 1, 2, 3))):
            y = yc + alea.uniform(-0.5, 0.5)
            x = alea.uniform(7.7, 9.5)
            z = -0.03 - max(0.0, x - 8.3) ** 1.6 * 0.9 + 0.02
            taille = alea.uniform(0.08, 0.42)
            n = alea.randint(3, 9)
            for _ in range(n):
                ang = alea.uniform(-0.8, 0.8)
                h = taille * alea.uniform(0.5, 1.0)
                l = alea.uniform(0.006, 0.014)
                base = len(verts)
                verts += [(x, y - l, z), (x, y + l, z), (x, y + math.sin(ang) * h, z + math.cos(ang) * h)]
                faces.append((base, base + 1, base + 2))
    objet(sc, "herbes", verts, faces, m)


def scene(pourcentage):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    sc = bpy.context.scene
    sc.render.engine = "CYCLES"
    sc.cycles.device = "CPU"
    sc.cycles.samples = 64
    sc.cycles.seed = 1
    sc.cycles.use_denoising = False
    sc.render.resolution_x, sc.render.resolution_y = 1920, 1080
    sc.render.resolution_percentage = pourcentage
    sc.view_settings.view_transform = "AgX"
    sc.view_settings.look = "AgX - Medium High Contrast"
    sc.view_settings.exposure = -2.4
    sc.render.image_settings.file_format = "JPEG"
    sc.render.image_settings.quality = 90

    ciel(sc)

    # Les chaînes : de la plus proche, sombre, à la plus lointaine, presque
    # de la couleur du ciel.
    for d, h, c, e, g in (
        (26000, 1350, (0.50, 0.36, 0.34), 1.0, 4),
        (12000, 480, (0.30, 0.20, 0.22), 0.9, 3),
        (5000, 110, (0.15, 0.10, 0.12), 0.8, 2),
        (1800, 25, (0.06, 0.045, 0.05), 0.6, 1),
    ):
        chaine(sc, d, h, c, e, g)
    crete(sc)
    tireuse(sc)
    herbes(sc)

    cd = bpy.data.cameras.new("oeil")
    cd.lens = 42
    cd.clip_end = 100000
    cam = bpy.data.objects.new("oeil", cd)
    sc.collection.objects.link(cam)
    sc.camera = cam
    cam.location = (-3.2, 0.4, -0.15)
    cam.rotation_euler = (math.radians(90 + 4.6), 0, math.radians(-90 - 1.5))


def nettoyer(chemin):
    """Retire du JPEG les blocs où Cycles note ses durées : la même image,
    octet pour octet."""
    with open(chemin, "rb") as f:
        b = f.read()
    sortie, i = bytearray(b[:2]), 2
    while b[i] == 0xFF and b[i + 1] != 0xDA:
        n = 2 + int.from_bytes(b[i + 2:i + 4], "big")
        if not (0xE1 <= b[i + 1] <= 0xEF or b[i + 1] == 0xFE):
            sortie += b[i:i + n]
        i += n
    sortie += b[i:]
    with open(chemin, "wb") as f:
        f.write(sortie)


scene(int(args[1]) if len(args) > 1 else 100)
chemin = os.path.join(args[0], "garde.jpg")
bpy.context.scene.render.filepath = chemin
bpy.ops.render.render(write_still=True)
nettoyer(chemin)
print(f"{chemin} : 1920×1080")
