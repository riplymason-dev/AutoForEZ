//go:build windows

// Package platform — всё, что зависит от ОС: системные диалоги, окно приложения, проводник.
package platform

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
)

const createNoWindow = 0x08000000

func psRun(script string) (string, error) {
	u := utf16.Encode([]rune("[Console]::OutputEncoding=New-Object System.Text.UTF8Encoding($false);\n" + script))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = append(b, byte(c), byte(c>>8))
	}
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

const psOwner = `Add-Type -AssemblyName System.Windows.Forms
$top = New-Object System.Windows.Forms.Form
$top.TopMost = $true
$top.StartPosition = 'CenterScreen'
$top.ShowInTaskbar = $false
$top.Opacity = 0
$top.Show()
$top.Activate()
`

// PickFolder показывает системный диалог выбора папки. Пустая строка — отмена.
func PickFolder(title, initial string) (string, error) {
	s := psOwner + `
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = '` + psEsc(title) + `'
$d.ShowNewFolderButton = $true
` + initialPS(initial, "SelectedPath") + `
if ($d.ShowDialog($top) -eq 'OK') { [Console]::Out.Write($d.SelectedPath) }`
	return psRun(s)
}

// PickFiles показывает диалог выбора нескольких изображений.
func PickFiles(title, initial string) ([]string, error) {
	s := psOwner + `
$d = New-Object System.Windows.Forms.OpenFileDialog
$d.Title = '` + psEsc(title) + `'
$d.Multiselect = $true
$d.Filter = 'Images (*.jpg;*.jpeg;*.png;*.tif;*.tiff;*.bmp)|*.jpg;*.jpeg;*.png;*.tif;*.tiff;*.bmp|All files (*.*)|*.*'
` + initialPS(initial, "InitialDirectory") + `
if ($d.ShowDialog($top) -eq 'OK') { [Console]::Out.Write(($d.FileNames -join "` + "`n" + `")) }`
	out, err := psRun(s)
	if out == "" {
		return nil, err
	}
	var res []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			res = append(res, l)
		}
	}
	return res, err
}

func initialPS(p, prop string) string {
	if p == "" {
		return ""
	}
	return "$d." + prop + " = '" + psEsc(p) + "'\n"
}

func psEsc(s string) string { return strings.ReplaceAll(s, "'", "''") }

// OpenFolder открывает папку в проводнике.
func OpenFolder(p string) error {
	return exec.Command("explorer.exe", filepath.Clean(p)).Start()
}

func findEdge() string {
	var cand []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if base := os.Getenv(env); base != "" {
			cand = append(cand,
				filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
				filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
		}
	}
	for _, c := range cand {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// LaunchWindow открывает окно приложения (Edge/Chrome в режиме --app без адресной строки).
func LaunchWindow(url, profileDir string) error {
	exe := findEdge()
	if exe == "" {
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	_ = os.MkdirAll(profileDir, 0o755)
	cmd := exec.Command(exe, "--app="+url, "--user-data-dir="+profileDir,
		"--window-size=1320,860", "--no-first-run", "--no-default-browser-check",
		"--disable-features=Translate,msEdgeSidebar",
		// не усыплять страницу, когда окно свёрнуто или перекрыто (иначе пинги замирают)
		"--disable-background-timer-throttling", "--disable-renderer-backgrounding",
		"--disable-backgrounding-occluded-windows")
	return cmd.Start()
}

var ErrNoDialog = errors.New("dialog unavailable")

// OpenURL открывает ссылку в браузере по умолчанию.
func OpenURL(u string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
}
