package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func browserPath() (string, error) {
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		if p, e := exec.LookPath(name); e == nil {
			return p, nil
		}
	}
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if root == "" {
			continue
		}
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			p := filepath.Join(root, rel)
			if f, e := os.Stat(p); e == nil && !f.IsDir() {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("Microsoft Edge ou Google Chrome introuvable. Installez l'un des deux pour le mode DX11 ANGLE")
}
func browser(url string) error {
	p, e := browserPath()
	if e != nil {
		return e
	}
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return fmt.Errorf("LOCALAPPDATA introuvable")
	}
	profile := filepath.Join(root, "PADDOCK2020", "DX11-Browser")
	if e = os.MkdirAll(profile, 0755); e != nil {
		return e
	}
	return exec.Command(p, "--user-data-dir="+profile, "--use-angle=d3d11", "--use-gl=angle", "--no-first-run", "--no-default-browser-check", "--app="+url).Start()
}
func bindGame(dir string) (net.Listener, string, bool, error) {
	id := fmt.Sprintf("PADDOCK-4.23-%x", sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dir)))))
	for port := 8765; port <= 8785; port++ {
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		url := "http://" + addr
		ln, e := net.Listen("tcp4", addr)
		if e == nil {
			return ln, url, false, nil
		}
		c := http.Client{Timeout: 350 * time.Millisecond}
		if res, err := c.Get(url + "/__version"); err == nil {
			b, _ := io.ReadAll(io.LimitReader(res.Body, 256))
			res.Body.Close()
			if strings.TrimSpace(string(b)) == id {
				return nil, url, true, nil
			}
		}
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, "", false, e
	}
	return ln, "http://" + ln.Addr().String(), false, nil
}
func main() {
	p, e := os.Executable()
	if e != nil {
		log.Fatal(e)
	}
	dir := filepath.Dir(p)
	if _, e = os.Stat(filepath.Join(dir, "index.html")); e != nil {
		fmt.Println("Placez ce lanceur dans le dossier contenant index.html, puis relancez.")
		fmt.Scanln()
		return
	}
	ln, url, reuse, e := bindGame(dir)
	if len(os.Args) > 1 && os.Args[1] == "--lan" {
		if ln != nil {
			ln.Close()
		}
		ln, e = net.Listen("tcp4", "0.0.0.0:8790")
		url = "http://127.0.0.1:8790"
		reuse = false
		fmt.Println("Mode LAN: les autres joueurs ouvrent http://ADRESSE-IP-DU-PC:8790 sur le meme reseau.")
	}
	if e != nil {
		fmt.Println(e)
		fmt.Scanln()
		return
	}
	if reuse {
		if e = browser(url + "/index.html"); e != nil {
			fmt.Println(e)
			fmt.Scanln()
		}
		return
	}
	defer ln.Close()
	id := fmt.Sprintf("PADDOCK-4.23-%x", sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dir)))))
	mux := http.NewServeMux()
	network39(mux)
	mux.HandleFunc("/__version", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, id) })
	fs := http.FileServer(http.Dir(dir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
	fmt.Println("PADDOCK 2020 4.19 - Direct3D 11 via ANGLE\n" + url + "\nGardez cette fenetre ouverte. Fermez-la pour arreter le serveur.")
	if url != "http://127.0.0.1:8765" {
		fmt.Println("Port habituel indisponible : port de secours actif. Les sauvegardes du port habituel restent intactes mais ne sont pas visibles ici.")
	}
	if e = browser(url + "/index.html"); e != nil {
		fmt.Println(e)
		fmt.Scanln()
		return
	}
	log.Fatal(http.Serve(ln, mux))
}

type Player39 struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Team   string  `json:"team"`
	Garage int     `json:"garage"`
	Role   int     `json:"role"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Yaw    float64 `json:"yaw"`
	Moving bool    `json:"moving"`
	Ready  bool    `json:"ready"`
	last   time.Time
	Token  string `json:"-"`
}

func network39(mux *http.ServeMux) {
	var mu sync.Mutex
	players := map[string]*Player39{}
	type Chat43 struct {
		Seq     int    `json:"seq"`
		Name    string `json:"name"`
		Message string `json:"message"`
	}
	var chat []Chat43
	seq := 0
	lastChat := map[string]time.Time{}
	prune := func() {
		for id, p := range players {
			if time.Since(p.last) > 120*time.Second {
				delete(players, id)
				delete(lastChat, id)
			}
		}
	}
	reply := func(w http.ResponseWriter, v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(v)
	}
	token := func() string {
		var b [24]byte
		if _, e := rand.Read(b[:]); e != nil {
			panic(e)
		}
		return hex.EncodeToString(b[:])
	}
	mux.HandleFunc("/api39/join", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		var q struct {
			Name, Team string
			Role       int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || len(q.Name) == 0 || len(q.Name) > 100 || len(q.Team) > 100 || q.Role < 0 || q.Role > 3 {
			http.Error(w, "Profil invalide", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		prune()
		used := [30]bool{}
		for _, p := range players {
			used[p.Garage] = true
		}
		slot := -1
		for i, v := range used {
			if !v {
				slot = i
				break
			}
		}
		if slot < 0 {
			http.Error(w, "Serveur complet", 409)
			return
		}
		p := &Player39{ID: token(), Token: token(), Name: q.Name, Team: q.Team, Garage: slot, Role: q.Role, last: time.Now()}
		players[p.ID] = p
		reply(w, map[string]interface{}{"id": p.ID, "token": p.Token, "garage": slot})
	})
	mux.HandleFunc("/api39/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		var q struct {
			ID, Token    string
			X, Y, Z, Yaw float64
			Moving       bool
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || math.Abs(q.X) > 10000 || math.Abs(q.Z) > 10000 || math.Abs(q.Y) > 1000 || math.Abs(q.Yaw) > 100000 {
			http.Error(w, "Etat invalide", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		prune()
		p := players[q.ID]
		if p == nil || p.Token != q.Token {
			http.Error(w, "Session expiree", 401)
			return
		}
		p.X = q.X
		p.Y = q.Y
		p.Z = q.Z
		p.Yaw = q.Yaw
		p.Moving = q.Moving
		p.Ready = true
		p.last = time.Now()
		list := []Player39{}
		for _, other := range players {
			if other.ID != p.ID && other.Ready {
				list = append(list, *other)
			}
		}
		reply(w, list)
	})
	mux.HandleFunc("/api39/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		var q struct {
			ID, Token, Message string
			Since              int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil || len([]rune(q.Message)) > 180 || q.Since < 0 {
			http.Error(w, "Message invalide", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		prune()
		p := players[q.ID]
		if p == nil || p.Token != q.Token {
			http.Error(w, "Session expiree", 401)
			return
		}
		p.last = time.Now()
		msg := strings.TrimSpace(q.Message)
		if msg != "" {
			if time.Since(lastChat[q.ID]) < 700*time.Millisecond {
				http.Error(w, "Limite de messages", 429)
				return
			}
			lastChat[q.ID] = time.Now()
			seq++
			chat = append(chat, Chat43{seq, p.Name, msg})
			if len(chat) > 100 {
				chat = chat[len(chat)-100:]
			}
		}
		list := []Chat43{}
		for _, m := range chat {
			if m.Seq > q.Since {
				list = append(list, m)
			}
		}
		reply(w, list)
	})
	mux.HandleFunc("/api39/leave", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		var q struct{ ID, Token string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&q) != nil {
			http.Error(w, "Invalide", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if p := players[q.ID]; p != nil && p.Token == q.Token {
			delete(players, q.ID)
			delete(lastChat, q.ID)
		}
		reply(w, true)
	})
}
