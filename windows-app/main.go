//go:build windows

// שועל המדבר ל-Windows: פותח את המשחק בחלון משלו, בלי אינטרנט ובלי התקנה.
package main

import (
	_ "embed"
	"net/url"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed index.html
var game []byte

func message(text string) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("שועל המדבר")
	windows.MessageBox(0, t, c, windows.MB_OK|windows.MB_ICONERROR)
}

func main() {
	runtime.LockOSThread()

	// המשחק והשיא נשמרים בתיקייה קבועה של המשתמש
	base, err := os.UserCacheDir()
	if err != nil {
		message("לא נמצאה תיקייה לשמירת המשחק.")
		return
	}
	dir := filepath.Join(base, "DesertFox")
	page := filepath.Join(dir, "game.html")
	if err = os.MkdirAll(dir, 0o755); err == nil {
		err = os.WriteFile(page, game, 0o644)
	}
	if err != nil {
		message("לא הצלחתי לשמור את המשחק במחשב.")
		return
	}
	address := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(page)}).String()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus: true,
		DataPath:  filepath.Join(dir, "data"),
		WindowOptions: webview2.WindowOptions{
			Title: "שועל המדבר", Width: 1100, Height: 700, IconId: 1, Center: true,
		},
	})
	if w == nil {
		// אין WebView2 במחשב: פותחים את המשחק בדפדפן הרגיל
		verb, _ := windows.UTF16PtrFromString("open")
		file, _ := windows.UTF16PtrFromString(page)
		if windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL) != nil {
			message("לא הצלחתי לפתוח את המשחק.")
		}
		return
	}
	defer w.Destroy()
	w.Navigate(address)
	w.Run()
}
