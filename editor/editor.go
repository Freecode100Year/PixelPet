package editor

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"pixelpet/backup"
	"pixelpet/pet"
	"runtime"
	"strings"
)

//go:embed page.html
var pageHTML []byte

// keep embed import alive
var _ embed.FS

func Run() error {
	addr := "127.0.0.1:18524"

	mux := http.NewServeMux()
	mux.HandleFunc("/", servePage)
	mux.HandleFunc("/save", handleSave)
	mux.HandleFunc("/sprite", handleSprite)

	fmt.Printf("PixelPet 像素编辑器: http://%s\n", addr)
	fmt.Println("按 Ctrl+C 关闭。")

	go openBrowser("http://" + addr)
	return http.ListenAndServe(addr, mux)
}

func servePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(pageHTML)
}

func handleSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read error", 500)
		return
	}
	data := string(body)
	if idx := strings.Index(data, ","); idx >= 0 {
		data = data[idx+1:]
	}
	pngData, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		http.Error(w, "decode error", 400)
		return
	}

	dir, err := backup.SaveDir()
	if err != nil {
		http.Error(w, "config dir error", 500)
		return
	}
	spritePath := filepath.Join(dir, "custom_sprite.png")
	if err := os.WriteFile(spritePath, pngData, 0644); err != nil {
		http.Error(w, "save error", 500)
		return
	}

	if save, err := backup.Load(); err == nil && save != nil {
		save.Sprite = pet.SpriteConfig{
			Mode:             pet.SpriteCustom,
			CustomPath:       spritePath,
			ApplyFactionGear: true,
		}
		_ = backup.Save(save)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"path":   spritePath,
	})
}

func handleSprite(w http.ResponseWriter, r *http.Request) {
	dir, err := backup.SaveDir()
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	data, err := os.ReadFile(filepath.Join(dir, "custom_sprite.png"))
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(data)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
