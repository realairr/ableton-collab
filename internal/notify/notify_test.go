package notify

import (
	"os"
	"strings"
	"testing"
)

func TestClean(t *testing.T) {
	if got := clean("a\nb\x1b[31mc\x7f"); got != "a b [31mc " {
		t.Fatalf("clean = %q", got)
	}
	if got := []rune(clean(strings.Repeat("ż", 300))); len(got) != 201 {
		t.Fatalf("len = %d", len(got))
	}
}

// Prawdziwe powiadomienie na tym komputerze: ABCOLLAB_NOTIFY=1 go test ./internal/notify
func TestSendLive(t *testing.T) {
	if os.Getenv("ABCOLLAB_NOTIFY") == "" {
		t.Skip("ABCOLLAB_NOTIFY=1 shows a real notification")
	}
	if err := Send(`abcollab <test> & "quotes"`, `Bartek' ; rm -rf / $(x) wants to join`); err != nil {
		t.Fatal(err)
	}
}
