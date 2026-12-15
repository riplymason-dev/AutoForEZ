package server

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"autoforez/core"
)

type jobItem struct {
	Path  string      `json:"path"`
	Quads []core.Quad `json:"quads"` // если пусто — фото ищутся автоматически
}

type jobState struct {
	ID      string         `json:"id"`
	Status  string         `json:"status"` // running | done | canceled
	Total   int            `json:"total"`
	Done    int            `json:"done"`
	Photos  int            `json:"photos"`
	Current string         `json:"current"`
	Errors  []string       `json:"errors"`
	OutDir  string         `json:"outDir"`
	PerFile map[string]int `json:"perFile"`
	cancel  bool
}

type jobStore struct {
	mu   sync.Mutex
	n    int
	jobs map[string]*jobState
}

func (s *Server) hProcess(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Items      []jobItem  `json:"items"`
		OutDir     string     `json:"outDir"`
		Format     string     `json:"format"` // jpg | png | tif
		Subfolders bool       `json:"subfolders"`
		Template   string     `json:"template"` // шаблон имени, см. buildName
		Start      int        `json:"start"`    // с какого числа считать {N}
		Params     paramsJSON `json:"params"`
	}
	if err := readJSON(r, &q); err != nil || len(q.Items) == 0 || q.OutDir == "" {
		writeJSON(w, map[string]any{"error": "bad request"})
		return
	}
	if err := os.MkdirAll(q.OutDir, 0o755); err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	ext := map[string]string{"png": ".png", "tif": ".tif"}[q.Format]
	if ext == "" {
		ext = ".jpg"
	}
	s.jobs.mu.Lock()
	s.jobs.n++
	if s.jobs.jobs == nil {
		s.jobs.jobs = map[string]*jobState{}
	}
	js := &jobState{ID: fmt.Sprint(s.jobs.n), Status: "running", Total: len(q.Items), OutDir: q.OutDir, PerFile: map[string]int{}}
	s.jobs.jobs[js.ID] = js
	s.jobs.mu.Unlock()
	P := q.Params.core()

	if q.Start < 0 {
		q.Start = 0
	}
	naming := &namer{tpl: q.Template, next: q.Start, date: today(), used: map[string]bool{}}
	s.busy.Add(1)
	go func() {
		defer s.busy.Add(-1)
		set := func(f func()) { s.jobs.mu.Lock(); f(); s.jobs.mu.Unlock() }
		for _, it := range q.Items {
			var stop bool
			set(func() { stop = js.cancel; js.Current = filepath.Base(it.Path) })
			if stop {
				set(func() { js.Status = "canceled" })
				return
			}
			n, err := processOne(it, q.OutDir, ext, q.Subfolders, P, naming)
			set(func() {
				js.Done++
				js.Photos += n
				js.PerFile[it.Path] = n
				if err != nil {
					js.Errors = append(js.Errors, filepath.Base(it.Path)+": "+err.Error())
				}
			})
		}
		set(func() { js.Status = "done"; js.Current = "" })
	}()
	writeJSON(w, map[string]string{"id": js.ID})
}

// namer выдаёт уникальные имена файлов в рамках одного запуска.
type namer struct {
	tpl  string
	next int
	date string
	used map[string]bool
}

func (m *namer) name(dir, stem string, n int, ext string) string {
	base := buildName(m.tpl, stem, n, m.next, m.date)
	m.next++
	name := base
	for i := 2; m.used[strings.ToLower(filepath.Join(dir, name+ext))]; i++ {
		name = fmt.Sprintf("%s (%d)", base, i)
	}
	full := filepath.Join(dir, name+ext)
	m.used[strings.ToLower(full)] = true
	return full
}

func processOne(it jobItem, outDir, ext string, sub bool, P core.Params, nm *namer) (int, error) {
	img, err := core.Load(it.Path)
	if err != nil {
		return 0, err
	}
	d := core.Detect(img, P) // нужен цвет фона листа и масштаб
	quads := it.Quads
	if len(quads) == 0 {
		quads = d.Quads
	}
	stem := strings.TrimSuffix(filepath.Base(it.Path), filepath.Ext(it.Path))
	dir := outDir
	if sub {
		dir = filepath.Join(outDir, stem)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	for i, q := range quads {
		out := core.Extract(img, q, d, P)
		name := nm.name(dir, stem, i+1, ext)
		if err := core.Save(out, name, P.Quality); err != nil {
			return i, err
		}
	}
	return len(quads), nil
}

func (s *Server) hJob(w http.ResponseWriter, r *http.Request) {
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	js := s.jobs.jobs[r.URL.Query().Get("id")]
	if js == nil {
		writeJSON(w, map[string]any{"error": "no such job"})
		return
	}
	writeJSON(w, js)
}

func (s *Server) hCancel(w http.ResponseWriter, r *http.Request) {
	var q struct {
		ID string `json:"id"`
	}
	readJSON(r, &q)
	s.jobs.mu.Lock()
	if js := s.jobs.jobs[q.ID]; js != nil {
		js.cancel = true
	}
	s.jobs.mu.Unlock()
	writeJSON(w, map[string]bool{"ok": true})
}
