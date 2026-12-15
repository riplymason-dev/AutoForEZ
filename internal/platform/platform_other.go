//go:build !windows

// Package platform — заглушки для разработки на Linux/macOS (диалоги читают переменные окружения).
package platform

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

func PickFolder(title, initial string) (string, error) { return os.Getenv("AUTOFOREZ_TEST_DIR"), nil }

func PickFiles(title, initial string) ([]string, error) {
	if v := os.Getenv("AUTOFOREZ_TEST_FILES"); v != "" {
		return strings.Split(v, ","), nil
	}
	return nil, nil
}

func OpenFolder(p string) error { return nil }

func LaunchWindow(url, profileDir string) error {
	for _, b := range []string{"google-chrome", "chromium", "microsoft-edge"} {
		if p, err := exec.LookPath(b); err == nil {
			return exec.Command(p, "--app="+url, "--user-data-dir="+profileDir).Start()
		}
	}
	return errors.New("no browser")
}

func OpenURL(u string) error { return nil }
