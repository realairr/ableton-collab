// Package notify: powiadomienia systemowe z dzwiekiem (widac je nad Live'em,
// gdy panel abcollab jest schowany). Bez zaleznosci - narzedzia systemu:
// Windows toast przez PowerShell, Linux notify-send, macOS osascript.
package notify

import "strings"

// Send pokazuje powiadomienie i odtwarza dzwiek. Tekst moze pochodzic od
// innych osob (nazwy urzadzen) - nigdy nie trafia do linii polecen jako kod.
func Send(title, body string) error { return send(clean(title), clean(body)) }

// clean: bez znakow sterujacych, jedna linia, rozsadna dlugosc.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}
