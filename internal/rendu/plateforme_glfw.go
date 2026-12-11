//go:build linux && cgo && glfw

package rendu

/*
// Fonction de la GLFW que raylib-go compile avec elle.
extern void glfwInitHint(int hint, int value);
*/
import "C"

import "os"

// preferX11 demande à la GLFW la fenêtre X11 (XWayland sous Wayland) quand
// un serveur X est là. Sous Wayland, la GLFW ne sait pas poser d'icône, et
// raylib efface l'app_id qui permettrait au bureau de la trouver : la
// fenêtre s'afficherait avec une icône générique.
func preferX11() {
	if os.Getenv("DISPLAY") == "" {
		return
	}
	const glfwPlatform, glfwPlatformX11 = 0x00050003, 0x00060004
	C.glfwInitHint(glfwPlatform, glfwPlatformX11)
}
