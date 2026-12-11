//go:build !(linux && cgo && glfw)

package rendu

// preferX11 : seule la GLFW sous Linux a le choix entre X11 et Wayland.
func preferX11() {}
