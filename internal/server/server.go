// Package server — локальный HTTP-сервер, на котором работает интерфейс AUTOFOREZ.
package server

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"autoforez/core"
	"autoforez/internal/platform"
)

//go:embed web
var webFS embed.FS

// Version — версия программы.
const Version = "2.03"

// RepoURL — страница проекта (единственная ссылка, которую программа открывает в браузере).
const RepoURL = "https://github.com/riplymason-dev/AutoForEZ"

type Server struct {
	token    string
	listener net.Listener
	mux      *http.ServeMux

	mu       sync.Mutex
	busy     atomic.Int32 // >0, пока идёт обработка или открыт системный диалог
	lastPing time.Time
	pinged   bool

	cache  imageCache
	thumbs thumbCache
	jobs   jobStore
}

// New создаёт сервер на случайном порту 127.0.0.1.
func New() (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := make([]byte, 12)
	rand.Read(b)
	s := &Server{token: hex.EncodeToString(b), listener: ln, mux: http.NewServeMux()}
	s.thumbs.sem = make(chan struct{}, 2)
	s.routes()
	return s, nil
}

// URL — адрес для открытия окна.
func (s *Server) URL() string {
	return fmt.Sprintf("http://%s/%s/", s.listener.Addr().String(), s.token)
}

// Serve запускает сервер; завершает процесс, когда окно закрыто (нет пингов).
func (s *Server) Serve(waitForWindow bool) error {
	s.lastPing = time.Now()
	if waitForWindow {
		go s.watchdog()
	}
	return http.Serve(s.listener, http.HandlerFunc(s.guard))
}

func (s *Server) watchdog() {
	for range time.Tick(2 * time.Second) {
		s.mu.Lock()
		idle := time.Since(s.lastPing)
		pinged := s.pinged
		s.mu.Unlock()
		// Окно в фоне/свёрнутое браузер может надолго «усыплять» (таймеры страницы замедляются),
		// поэтому ждём долго и не выходим, пока идёт работа или открыт диалог.
		if s.busy.Load() > 0 {
			continue
		}
		if (pinged && idle > 90*time.Second) || (!pinged && idle > 180*time.Second) {
			os.Exit(0)
		}
	}
}

// guard пропускает только запросы к своему адресу с секретным токеном
// (защита от чужих сайтов и DNS-rebinding).
func (s *Server) guard(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.Host)
	if host != "127.0.0.1" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	prefix := "/" + s.token + "/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	r2 := new(http.Request)
	*r2 = *r
	u := *r.URL
	u.Path = "/" + strings.TrimPrefix(r.URL.Path, prefix)
	r2.URL = &u
	w.Header().Set("Cache-Control", "no-store")
	s.mux.ServeHTTP(w, r2)
}

func (s *Server) routes() {
	sub, _ := fs.Sub(webFS, "web")
	s.mux.Handle("/", http.FileServer(http.FS(sub)))
	s.mux.HandleFunc("/api/ping", s.hPing)
	s.mux.HandleFunc("/api/info", s.hInfo)
	s.mux.HandleFunc("/api/pick-folder", s.hPickFolder)
	s.mux.HandleFunc("/api/pick-files", s.hPickFiles)
	s.mux.HandleFunc("/api/list", s.hList)
	s.mux.HandleFunc("/api/detect", s.hDetect)
	s.mux.HandleFunc("/preview", s.hPreview)
	s.mux.HandleFunc("/thumb", s.hThumb)
	s.mux.HandleFunc("/api/process", s.hProcess)
	s.mux.HandleFunc("/api/job", s.hJob)
	s.mux.HandleFunc("/api/cancel", s.hCancel)
	s.mux.HandleFunc("/api/open", s.hOpen)
	s.mux.HandleFunc("/api/open-repo", func(w http.ResponseWriter, r *http.Request) {
		platform.OpenURL(RepoURL)
		writeJSON(w, map[string]bool{"ok": true})
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 8<<20)).Decode(v)
}

func (s *Server) hPing(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.lastPing, s.pinged = time.Now(), true
	s.mu.Unlock()
	writeJSON(w, map[string]bool{"ok": true})
}

func (s *Server) hInfo(w http.ResponseWriter, r *http.Request) {
	home, _ := os.UserHomeDir()
	writeJSON(w, map[string]any{"version": Version, "home": home, "repo": RepoURL})
}

type pathReq struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

func (s *Server) hPickFolder(w http.ResponseWriter, r *http.Request) {
	var q pathReq
	readJSON(r, &q)
	s.busy.Add(1)
	defer s.busy.Add(-1)
	p, _ := platform.PickFolder(q.Title, q.Path)
	writeJSON(w, map[string]string{"path": p})
}

func (s *Server) hPickFiles(w http.ResponseWriter, r *http.Request) {
	var q pathReq
	readJSON(r, &q)
	s.busy.Add(1)
	defer s.busy.Add(-1)
	ps, _ := platform.PickFiles(q.Title, q.Path)
	var files []fileInfo
	for _, p := range ps {
		if fi, ok := statImage(p); ok {
			files = append(files, fi)
		}
	}
	writeJSON(w, map[string]any{"files": files})
}

type fileInfo struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func statImage(p string) (fileInfo, bool) {
	st, err := os.Stat(p)
	if err != nil || st.IsDir() || !core.IsImage(p) {
		return fileInfo{}, false
	}
	return fileInfo{Path: p, Name: filepath.Base(p), Size: st.Size()}, true
}

func (s *Server) hList(w http.ResponseWriter, r *http.Request) {
	var q pathReq
	readJSON(r, &q)
	ents, err := os.ReadDir(q.Path)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	var files []fileInfo
	for _, e := range ents {
		if fi, ok := statImage(filepath.Join(q.Path, e.Name())); ok {
			files = append(files, fi)
		}
	}
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name) })
	writeJSON(w, map[string]any{"dir": q.Path, "files": files, "out": filepath.Join(q.Path, "AUTOFOREZ")})
}

func (s *Server) hOpen(w http.ResponseWriter, r *http.Request) {
	var q pathReq
	readJSON(r, &q)
	if st, err := os.Stat(q.Path); err == nil && st.IsDir() {
		platform.OpenFolder(q.Path)
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// ---------- кэш изображений и предпросмотров ----------

type imageCache struct {
	mu      sync.Mutex
	path    string
	mod     time.Time
	img     *image.RGBA
	preview []byte
	pw, ph  int
}

func (c *imageCache) get(p string) (*image.RGBA, []byte, int, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, err := os.Stat(p)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	if c.img != nil && c.path == p && c.mod.Equal(st.ModTime()) {
		return c.img, c.preview, c.pw, c.ph, nil
	}
	img, err := core.Load(p)
	if err != nil {
		return nil, nil, 0, 0, err
	}
	pv := core.Preview(img, 1800)
	var buf bytes.Buffer
	jpeg.Encode(&buf, pv, &jpeg.Options{Quality: 88})
	c.path, c.mod, c.img, c.preview = p, st.ModTime(), img, buf.Bytes()
	c.pw, c.ph = pv.Bounds().Dx(), pv.Bounds().Dy()
	return c.img, c.preview, c.pw, c.ph, nil
}

type paramsJSON struct {
	Thresh  float64 `json:"thresh"`
	MinArea float64 `json:"minArea"`
	Inset   float64 `json:"inset"`
	Quality int     `json:"quality"`
	Border  bool    `json:"border"`
	Split   bool    `json:"split"`
}

func (p paramsJSON) core() core.Params {
	d := core.DefaultParams()
	if p.Thresh > 0 {
		d.Thresh = p.Thresh
	}
	if p.MinArea > 0 {
		d.MinArea = p.MinArea
	}
	if p.Quality > 0 {
		d.Quality = p.Quality
	}
	d.Inset, d.Border, d.Split = p.Inset, p.Border, p.Split
	return d
}

func (s *Server) hDetect(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Path   string     `json:"path"`
		Params paramsJSON `json:"params"`
	}
	if err := readJSON(r, &q); err != nil || !core.IsImage(q.Path) {
		writeJSON(w, map[string]any{"error": "bad request"})
		return
	}
	img, _, pw, ph, err := s.cache.get(q.Path)
	if err != nil {
		writeJSON(w, map[string]any{"error": err.Error()})
		return
	}
	d := core.Detect(img, q.Params.core())
	writeJSON(w, map[string]any{"width": d.Width, "height": d.Height, "pw": pw, "ph": ph, "quads": d.Quads})
}

func (s *Server) hPreview(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if !core.IsImage(p) {
		http.NotFound(w, r)
		return
	}
	_, pv, _, _, err := s.cache.get(p)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(pv)
}

type thumbCache struct {
	mu  sync.Mutex
	m   map[string][]byte
	sem chan struct{}
}

func (s *Server) hThumb(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if !core.IsImage(p) {
		http.NotFound(w, r)
		return
	}
	st, err := os.Stat(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	key := fmt.Sprintf("%s|%d", p, st.ModTime().UnixNano())
	s.thumbs.mu.Lock()
	b, ok := s.thumbs.m[key]
	s.thumbs.mu.Unlock()
	if !ok {
		s.thumbs.sem <- struct{}{}
		img, err := core.Load(p)
		if err == nil {
			t := core.Preview(img, 160)
			var buf bytes.Buffer
			jpeg.Encode(&buf, t, &jpeg.Options{Quality: 80})
			b = buf.Bytes()
		}
		<-s.thumbs.sem
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.thumbs.mu.Lock()
		if s.thumbs.m == nil {
			s.thumbs.m = map[string][]byte{}
		}
		s.thumbs.m[key] = b
		s.thumbs.mu.Unlock()
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "max-age=3600")
	w.Write(b)
}
