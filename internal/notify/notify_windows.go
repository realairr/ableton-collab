package notify

import (
	"encoding/xml"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// AppID PowerShella - zarejestrowany w kazdym Windows, wiec toast wyswietli
// sie bez instalowania skrotu z wlasnym AppUserModelID.
const appID = `{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe`

// Skrypt jest staly; XML toastu idzie przez zmienna srodowiskowa, wiec tekst
// od innych nie jest parsowany przez PowerShell.
const script = `[Windows.UI.Notifications.ToastNotificationManager,Windows.UI.Notifications,ContentType=WindowsRuntime] > $null
[Windows.Data.Xml.Dom.XmlDocument,Windows.Data.Xml.Dom.XmlDocument,ContentType=WindowsRuntime] > $null
$x = New-Object Windows.Data.Xml.Dom.XmlDocument
$x.LoadXml($env:ABCOLLAB_TOAST)
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($env:ABCOLLAB_TOAST_APP).Show([Windows.UI.Notifications.ToastNotification]::new($x))`

func toastXML(title, body string) string {
	esc := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	return `<toast><visual><binding template="ToastGeneric"><text>` + esc(title) + `</text><text>` + esc(body) +
		`</text></binding></visual><audio src="ms-winsoundevent:Notification.Default"/></toast>`
}

func send(title, body string) error {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "ABCOLLAB_TOAST="+toastXML(title, body), "ABCOLLAB_TOAST_APP="+appID)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd.Run()
}
