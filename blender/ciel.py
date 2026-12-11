"""Le ciel : un panorama équirectangulaire calculé par Cycles, un ciel
physique avec le soleil là où l'éclairage des modèles le place (azimut
135°, 40° de hauteur), et une couche de nuages.

    blender -b --factory-startup -P blender/ciel.py -- dossier

Écrit ciel-clair.jpg (beau temps, quelques cumulus) et ciel-couvert.jpg
(sous la pluie). Le centre de l'image regarde le nord, l'est est aux trois
quarts de la largeur ; l'image va de l'horizon au zénith ; sous l'horizon, le jeu
prolonge la première rangée. Le jeu
la pose sur une voûte autour de l'œil, et règle sa teinte pour que
l'horizon ait la couleur de la brume du relief."""

import math
import os
import sys

import bpy

LARGEUR = 4096
LAT_MIN = 0.0  # degrés
HAUTEUR = round(LARGEUR * (90 - LAT_MIN) / 360)

args = sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
if not args:
    sys.exit("usage : blender -b --factory-startup -P blender/ciel.py -- dossier")


def noeud(nt, type_, **reglages):
    n = nt.nodes.new(type_)
    for k, v in reglages.items():
        setattr(n, k, v)
    return n


def scene(couvert):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    sc = bpy.context.scene
    sc.render.engine = "CYCLES"
    sc.cycles.device = "CPU"
    sc.cycles.samples = 24
    sc.cycles.seed = 1
    sc.cycles.use_denoising = False
    sc.render.resolution_x, sc.render.resolution_y = LARGEUR, HAUTEUR
    sc.render.resolution_percentage = int(args[1]) if len(args) > 1 else 100
    # AgX adoucit le blanc de l'horizon en gris bleuté, celui de la brume.
    sc.view_settings.view_transform = "AgX"
    sc.view_settings.exposure = -3.7
    sc.render.image_settings.file_format = "JPEG"
    sc.render.image_settings.quality = 92

    # Le monde : le ciel physique, à 2 000 m.
    w = bpy.data.worlds.new("ciel")
    sc.world = w
    w.use_nodes = True
    nt = w.node_tree
    sky = noeud(nt, "ShaderNodeTexSky", sky_type="MULTIPLE_SCATTERING")
    sky.sun_elevation = math.radians(40)
    sky.sun_rotation = math.radians(135)
    sky.sun_disc = True
    sky.altitude = 2000
    sky.air_density = 1.0
    fond = nt.nodes["Background"]
    nt.links.new(sky.outputs[0], fond.inputs[0])

    # La caméra panoramique, à l'œil, regarde le nord (+x).
    cd = bpy.data.cameras.new("oeil")
    cd.type = "PANO"
    cd.panorama_type = "EQUIRECTANGULAR"
    cd.latitude_min = math.radians(LAT_MIN)
    cd.latitude_max = math.radians(90)
    cd.clip_end = 100000
    cam = bpy.data.objects.new("oeil", cd)
    sc.collection.objects.link(cam)
    sc.camera = cam
    cam.rotation_euler = (math.radians(90), 0, math.radians(-90))

    nuages(sc, couvert)


def nuages(sc, couvert):
    """Une nappe de nuages à 2 500 m au-dessus de l'œil, découpée par un
    bruit, qui s'efface au loin dans la brume."""
    hauteur, rayon = 2500.0, 60000.0
    me = bpy.data.meshes.new("nappe")
    me.from_pydata([(-rayon, -rayon, hauteur), (rayon, -rayon, hauteur), (rayon, rayon, hauteur), (-rayon, rayon, hauteur)],
                   [], [(0, 1, 2, 3)])
    ob = bpy.data.objects.new("nappe", me)
    sc.collection.objects.link(ob)
    ob.visible_shadow = False

    m = bpy.data.materials.new("nuages")
    m.use_nodes = True
    nt = m.node_tree
    nt.nodes.remove(nt.nodes["Principled BSDF"])
    sortie = nt.nodes["Material Output"]
    geo = noeud(nt, "ShaderNodeNewGeometry")
    # Le bruit, étiré dans le sens du vent dominant.
    ech = noeud(nt, "ShaderNodeVectorMath", operation="MULTIPLY")
    ech.inputs[1].default_value = (1 / 4200, 1 / 2600, 1 / 2000) if not couvert else (1 / 3600, 1 / 2400, 1 / 2000)
    nt.links.new(geo.outputs["Position"], ech.inputs[0])
    bruit = noeud(nt, "ShaderNodeTexNoise")
    bruit.inputs["Detail"].default_value = 8
    bruit.inputs["Roughness"].default_value = 0.58
    bruit.inputs["Lacunarity"].default_value = 2.1
    nt.links.new(ech.outputs[0], bruit.inputs["Vector"])
    # La couverture : ce qui dépasse le seuil devient nuage.
    seuil = (0.57, 0.70) if not couvert else (0.12, 0.34)
    dens = noeud(nt, "ShaderNodeMapRange")
    dens.inputs["From Min"].default_value, dens.inputs["From Max"].default_value = seuil
    nt.links.new(bruit.outputs["Fac"], dens.inputs["Value"])
    # Au loin, la nappe s'efface (sinon un mur de nuages à l'horizon).
    dist = noeud(nt, "ShaderNodeVectorMath", operation="LENGTH")
    nt.links.new(geo.outputs["Position"], dist.inputs[0])
    fondu = noeud(nt, "ShaderNodeMapRange")
    fondu.inputs["From Min"].default_value, fondu.inputs["From Max"].default_value = (3000, 14000) if not couvert else (5000, 30000)
    fondu.inputs["To Min"].default_value, fondu.inputs["To Max"].default_value = 1, 0
    nt.links.new(dist.outputs["Value"], fondu.inputs["Value"])
    alpha = noeud(nt, "ShaderNodeMath", operation="MULTIPLY")
    nt.links.new(dens.outputs["Result"], alpha.inputs[0])
    nt.links.new(fondu.outputs["Result"], alpha.inputs[1])
    # Le modelé : le cœur des nuages est plus sombre, les bords lumineux,
    # et un second bruit, fin, fait les bourgeons.
    fin = noeud(nt, "ShaderNodeTexNoise")
    fin.inputs["Scale"].default_value = 9
    fin.inputs["Detail"].default_value = 4
    nt.links.new(ech.outputs[0], fin.inputs["Vector"])
    ombre = noeud(nt, "ShaderNodeMath", operation="MULTIPLY_ADD")
    nt.links.new(bruit.outputs["Fac"], ombre.inputs[0])
    ombre.inputs[1].default_value = 1.6
    nt.links.new(fin.outputs["Fac"], ombre.inputs[2])
    teinte = noeud(nt, "ShaderNodeMapRange")
    teinte.inputs["From Min"].default_value, teinte.inputs["From Max"].default_value = (1.3, 2.2) if not couvert else (1.0, 2.0)
    nt.links.new(ombre.outputs[0], teinte.inputs["Value"])
    rampe = noeud(nt, "ShaderNodeMix", data_type="RGBA")
    clair = 14.0 if not couvert else 6.5
    rampe.inputs["A"].default_value = (clair, clair, clair * 0.98, 1)
    sombre = (6.5, 7.0, 8.2, 1) if not couvert else (3.4, 3.6, 4.0, 1)
    rampe.inputs["B"].default_value = sombre
    nt.links.new(teinte.outputs["Result"], rampe.inputs["Factor"])
    em = noeud(nt, "ShaderNodeEmission")
    nt.links.new(rampe.outputs["Result"], em.inputs["Color"])
    tr = noeud(nt, "ShaderNodeBsdfTransparent")
    mix = noeud(nt, "ShaderNodeMixShader")
    nt.links.new(alpha.outputs[0], mix.inputs[0])
    nt.links.new(tr.outputs[0], mix.inputs[1])
    nt.links.new(em.outputs[0], mix.inputs[2])
    nt.links.new(mix.outputs[0], sortie.inputs["Surface"])
    me.materials.append(m)


def nettoyer(chemin):
    """Retire du JPEG les commentaires et blocs d'application, où Cycles
    note ses durées de calcul : le même ciel, octet pour octet."""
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


for nom, couvert in (("ciel-clair", False), ("ciel-couvert", True)):
    scene(couvert)
    chemin = os.path.join(args[0], nom + ".jpg")
    bpy.context.scene.render.filepath = chemin
    bpy.ops.render.render(write_still=True)
    nettoyer(chemin)
    print(f"{chemin} : {LARGEUR}×{HAUTEUR}")
