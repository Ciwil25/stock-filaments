//go:build windows

package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed web/logo.png
var logoPNG []byte

var (
	user32                = syscall.NewLazyDLL("user32.dll")
	shell32               = syscall.NewLazyDLL("shell32.dll")
	procCreateIconFromRes = user32.NewProc("CreateIconFromResourceEx")
	procSendMessage       = user32.NewProc("SendMessageW")
	procSetAppID          = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
)

// La fenêtre Windows doit vivre sur le fil d'exécution principal.
func init() { runtime.LockOSThread() }

// openNative ouvre l'interface dans une vraie fenêtre de l'application
// (WebView2, inclus dans Windows 10 et 11) et ne rend la main qu'à sa
// fermeture. Elle renvoie false si WebView2 n'est pas disponible.
func openNative(url string) bool {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(os.Getenv("LOCALAPPDATA"), "StockFilaments", "webview"),
		WindowOptions: webview2.WindowOptions{
			Title:  "Stock filaments",
			Width:  1200,
			Height: 900,
			Center: true,
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	setIcon(w.Window())
	w.Navigate(url)
	w.Run()
	return true
}

// setIcon met le logo sur la fenêtre et dans la barre des tâches.
func setIcon(hwnd unsafe.Pointer) {
	if hwnd == nil || len(logoPNG) == 0 {
		return
	}
	const wmSetIcon, iconSmall, iconBig = 0x0080, 0, 1
	for _, s := range []struct{ kind, size uintptr }{{iconBig, 256}, {iconSmall, 32}} {
		h, _, _ := procCreateIconFromRes.Call(uintptr(unsafe.Pointer(&logoPNG[0])), uintptr(len(logoPNG)), 1, 0x00030000, s.size, s.size, 0)
		if h != 0 {
			procSendMessage.Call(uintptr(hwnd), wmSetIcon, s.kind, h)
		}
	}
}
