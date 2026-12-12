package rendu

// fsGrain : le grain des matières, calculé dans le shader des modèles. Le
// .glb porte la matière de chaque sommet dans sa coordonnée de texture
// (u = 10 + numéro, voir blender/commun.py) ; les formes que dessine le jeu
// lui-même ont u < 1 et restent lisses. Le grain se calcule dans le repère
// du modèle, en mètres : il suit le modèle quand il bouge. Il s'efface
// quand il devient plus fin qu'un pixel, pour ne pas scintiller au loin.
const fsGrain = `
float hacher(vec3 p) {
	p = fract(p * 0.3183099 + vec3(0.1, 0.7, 0.3));
	p *= 17.0;
	return fract(p.x * p.y * p.z * (p.x + p.y + p.z));
}
// bruit : un bruit de valeur lissé, de -1 à 1.
float bruit(vec3 p) {
	vec3 i = floor(p);
	vec3 f = fract(p);
	f = f * f * (3.0 - 2.0 * f);
	return 2.0 * mix(mix(mix(hacher(i), hacher(i + vec3(1, 0, 0)), f.x),
	                     mix(hacher(i + vec3(0, 1, 0)), hacher(i + vec3(1, 1, 0)), f.x), f.y),
	                 mix(mix(hacher(i + vec3(0, 0, 1)), hacher(i + vec3(1, 0, 1)), f.x),
	                     mix(hacher(i + vec3(0, 1, 1)), hacher(i + vec3(1, 1, 1)), f.x), f.y), f.z) - 1.0;
}
// fin : ce qui reste d'un motif de fréquence f (par mètre) : 1 quand il
// couvre plusieurs pixels, 0 quand il est plus fin qu'un pixel.
float fin(vec3 p, float f) {
	float w = length(fwidth(p)) * f;
	return 1.0 - smoothstep(0.25, 0.9, w);
}
// couche : un bruit de fréquence f, d'amplitude a, effacé s'il est trop fin.
float couche(vec3 p, float f, float a) {
	return a * fin(p, f) * bruit(p * f);
}
// grain renvoie le facteur qui multiplie la couleur de la matière m au
// point p du modèle.
float grain(float m, vec3 p) {
	if (m < 9.5) {
		return 1.0;
	}
	int id = int(m - 10.0 + 0.5);
	float g = 0.0;
	if (id == 1) { // toile : la trame croisée, et des taches
		float t = sin(6.2832 * 250.0 * (p.x + p.y)) * sin(6.2832 * 250.0 * (p.z - p.y));
		g = 0.07 * fin(p, 500.0) * t + couche(p, 4.0, 0.09) + couche(p, 16.0, 0.08) + couche(p, 60.0, 0.06);
	} else if (id == 2) { // bois : les fibres le long de la pièce (x), les cernes
		float r = length(p.yz) * 90.0 + 2.5 * bruit(p * vec3(3.0, 25.0, 25.0));
		g = 0.10 * fin(p, 90.0) * sin(6.2832 * r) + couche(p * vec3(0.15, 1.0, 1.0), 300.0, 0.06);
	} else if (id == 3) { // métal : un piqué fin, des rayures, des marbrures
		g = couche(p, 1.5, 0.08) + couche(p, 6.0, 0.08) + couche(p, 25.0, 0.05)
			+ couche(p * vec3(1.0, 12.0, 12.0), 40.0, 0.05) + couche(p, 300.0, 0.04);
	} else if (id == 4) { // pierre : grains, cailloux, veines
		g = couche(p, 6.0, 0.10) + couche(p, 25.0, 0.08) + couche(p, 90.0, 0.07) + couche(p, 300.0, 0.05);
	} else if (id == 5) { // crépi : le grain de l'enduit, et les taches de l'âge
		g = couche(p, 0.8, 0.07) + couche(p, 4.0, 0.05) + couche(p, 60.0, 0.06) + couche(p, 250.0, 0.06);
	} else if (id == 6) { // feuillage : des touffes plus claires ou plus sombres
		g = couche(p, 8.0, 0.14) + couche(p, 35.0, 0.12) + couche(p, 120.0, 0.08);
	} else if (id == 7) { // caoutchouc : presque lisse
		g = couche(p, 200.0, 0.04) + couche(p, 10.0, 0.04);
	} else if (id == 8) { // matière synthétique : un grain fin, mat
		g = couche(p, 350.0, 0.05) + couche(p, 12.0, 0.03);
	} else if (id == 9) { // cuir : le grain de la peau, l'usure
		g = couche(p, 160.0, 0.07) + couche(p, 15.0, 0.06);
	} else if (id == 10) { // écorce : des sillons le long du tronc (y)
		float s = bruit(p * vec3(18.0, 1.5, 18.0));
		g = 0.16 * fin(p, 18.0) * s + couche(p, 60.0, 0.08);
	}
	return 1.0 + g;
}
`
