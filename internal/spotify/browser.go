package spotify

import (
	"os/exec"
	"runtime"
)

// openBrowser is a var so tests can stub it out.
var openBrowser = defaultOpenBrowser

func defaultOpenBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
