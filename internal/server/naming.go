package server

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultTemplate — шаблон имени по умолчанию: имя скана и номер фото на нём.
const DefaultTemplate = "{name}_{n:2}"

var tokRe = regexp.MustCompile(`\{(name|n|N|date)(?::(\d{1,2}))?\}`)
var badName = strings.NewReplacer(`<`, "_", `>`, "_", `:`, "_", `"`, "_", `/`, "_", `\`, "_", `|`, "_", `?`, "_", `*`, "_")

// buildName подставляет в шаблон:
//
//	{name}   — имя файла-скана без расширения
//	{n}      — номер фото на этом скане (с 1), {n:3} — с нулями до 3 знаков
//	{N}      — сквозной номер фото за весь запуск (начиная с «start»), {N:4}
//	{date}   — дата обработки ГГГГ-ММ-ДД
func buildName(tpl, stem string, n, total int, date string) string {
	if strings.TrimSpace(tpl) == "" {
		tpl = DefaultTemplate
	}
	out := tokRe.ReplaceAllStringFunc(tpl, func(m string) string {
		g := tokRe.FindStringSubmatch(m)
		width := 0
		if g[2] != "" {
			width, _ = strconv.Atoi(g[2])
		}
		switch g[1] {
		case "name":
			return stem
		case "n":
			return fmt.Sprintf("%0*d", width, n)
		case "N":
			return fmt.Sprintf("%0*d", width, total)
		default:
			return date
		}
	})
	out = strings.TrimSpace(badName.Replace(out))
	out = strings.Trim(out, ". ")
	if out == "" {
		out = fmt.Sprintf("%s_%02d", stem, n)
	}
	if len(out) > 150 {
		out = out[:150]
	}
	return out
}

func today() string { return time.Now().Format("2006-01-02") }
