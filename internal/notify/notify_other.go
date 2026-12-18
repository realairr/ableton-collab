//go:build !windows

package notify

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
)

func send(title, body string) error {
	if runtime.GOOS == "darwin" {
		// tekst jako argumenty skryptu, nie sklejany w AppleScript
		return exec.Command("osascript",
			"-e", "on run argv",
			"-e", `display notification (item 2 of argv) with title (item 1 of argv) sound name "Glass"`,
			"-e", "end run", title, body).Run()
	}
	if _, err := exec.LookPath("notify-send"); err != nil {
		return errors.New("notifications need notify-send (libnotify)")
	}
	// "--" - tytul zaczynajacy sie od "-" nie jest opcja
	err := exec.Command("notify-send", "-a", "abcollab", "--", title, body).Run()
	sound()
	return err
}

// sound: dzwiek z motywu systemu; bez narzedzi - samo powiadomienie.
func sound() {
	if p, err := exec.LookPath("canberra-gtk-play"); err == nil {
		exec.Command(p, "-i", "message-new-instant").Start()
		return
	}
	const f = "/usr/share/sounds/freedesktop/stereo/message.oga"
	if p, err := exec.LookPath("paplay"); err == nil {
		if _, err := os.Stat(f); err == nil {
			exec.Command(p, f).Start()
		}
	}
}
