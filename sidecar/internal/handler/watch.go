package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/creack/pty"

	"anishelf-go/internal/db"
	"anishelf-go/internal/models"
)

type WatchHandler struct {
	db *db.DB
}

func NewWatchHandler(db *db.DB) *WatchHandler {
	return &WatchHandler{db: db}
}

func (h *WatchHandler) Watch(w http.ResponseWriter, r *http.Request) {
	var req models.WatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	settings, err := h.db.GetSettings()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	switch req.Mode {
	case "ani-cli":
		h.launchAniCli(w, req, settings)
	case "local":
		h.launchLocal(w, req, settings)
	default:
		h.launchAniCli(w, req, settings)
	}
}

func (h *WatchHandler) launchAniCli(w http.ResponseWriter, req models.WatchRequest, settings map[string]string) {
	aniCliPath := settings["ani_cli_path"]
	if aniCliPath == "" {
		aniCliPath = "ani-cli"
	}

	quality := settings["stream_quality"]
	if quality == "" {
		quality = "best"
	}

	args := []string{"-S", "1", "-e", strconv.Itoa(req.Episode)}
	if quality != "best" {
		args = append(args, "-q", quality)
	}
	args = append(args, req.Title)

	cmd := exec.Command(aniCliPath, args...)
	// ani-cli probes TERM to decide on colors; give it something reasonable.
	// When the app is launched from Finder/Dock on macOS, PATH is minimal
	// (/usr/bin:/bin:/usr/sbin:/sbin) and Homebrew tools that ani-cli shells
	// out to — mpv, fzf, curl, yt-dlp, etc — won't be found, so playback
	// silently fails. Prepend the standard Homebrew bin dirs.
	cmd.Env = buildAniCliEnv()

	// Allocate a pty so ani-cli has a controlling terminal without opening
	// Terminal.app. The player (IINA/mpv/VLC) is launched detached via `open -a`,
	// so killing ani-cli after playback starts doesn't affect the player.
	ptmx, err := pty.Start(cmd)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to launch ani-cli: %v", err),
		})
		return
	}

	// Drain pty output so ani-cli doesn't block on a full buffer.
	go io.Copy(io.Discard, ptmx)

	// Poll for a known player to appear, then give it a short buffer and kill
	// ani-cli so it doesn't linger on its post-playback menu.
	go func() {
		defer ptmx.Close()
		defer func() {
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
		}()

		deadline := time.Now().Add(90 * time.Second)
		for time.Now().Before(deadline) {
			if playerRunning() {
				time.Sleep(2 * time.Second)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()

	writeJSON(w, http.StatusOK, map[string]bool{"launched": true})
}

// buildAniCliEnv returns an environment for ani-cli with a PATH that includes
// the common Homebrew locations so its dependencies resolve even when the
// parent process was launched from Finder/Dock (which gives minimal PATH).
func buildAniCliEnv() []string {
	extraPaths := []string{
		"/opt/homebrew/bin",
		"/opt/homebrew/sbin",
		"/usr/local/bin",
		"/usr/local/sbin",
	}
	if home, err := os.UserHomeDir(); err == nil {
		extraPaths = append(extraPaths, filepath.Join(home, ".local", "bin"))
	}

	env := os.Environ()
	injected := false
	for i, e := range env {
		if strings.HasPrefix(e, "PATH=") {
			cur := strings.TrimPrefix(e, "PATH=")
			env[i] = "PATH=" + strings.Join(extraPaths, ":") + ":" + cur
			injected = true
			break
		}
	}
	if !injected {
		env = append(env, "PATH="+strings.Join(extraPaths, ":")+":/usr/bin:/bin:/usr/sbin:/sbin")
	}
	env = append(env, "TERM=xterm-256color")
	return env
}

func playerRunning() bool {
	for _, name := range []string{"IINA", "mpv", "VLC"} {
		if err := exec.Command("pgrep", "-xi", name).Run(); err == nil {
			return true
		}
	}
	return false
}

func (h *WatchHandler) launchLocal(w http.ResponseWriter, req models.WatchRequest, settings map[string]string) {
	libraryPath := settings["local_library_path"]
	if libraryPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "local library path not configured"})
		return
	}

	player := settings["player"]
	if player == "" {
		player = "mpv"
	}

	file, err := findEpisodeFile(libraryPath, req.Title, req.Episode)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	// Use 'open -a' on macOS for GUI apps like IINA
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		switch strings.ToLower(player) {
		case "iina":
			cmd = exec.Command("open", "-a", "IINA", file)
		case "vlc":
			cmd = exec.Command("open", "-a", "VLC", file)
		default:
			cmd = exec.Command(player, file)
		}
	} else {
		cmd = exec.Command(player, file)
	}

	if err := cmd.Start(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to launch player: %v", err),
		})
		return
	}
	go cmd.Wait()

	writeJSON(w, http.StatusOK, map[string]bool{"launched": true})
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

var videoExts = map[string]bool{
	".mkv": true, ".mp4": true, ".avi": true, ".webm": true, ".m4v": true,
}

var epRegex = regexp.MustCompile(`(?i)[- _.](?:e|ep|episode)?(\d{1,4})`)

func findEpisodeFile(basePath, title string, episode int) (string, error) {
	normalTitle := strings.ToLower(strings.ReplaceAll(title, " ", ""))

	matches, _ := filepath.Glob(filepath.Join(basePath, "*"))
	var targetDir string
	for _, m := range matches {
		base := strings.ToLower(strings.ReplaceAll(filepath.Base(m), " ", ""))
		if strings.Contains(base, normalTitle) || strings.Contains(normalTitle, base) {
			targetDir = m
			break
		}
	}
	if targetDir == "" {
		targetDir = basePath
	}

	files, _ := filepath.Glob(filepath.Join(targetDir, "*"))
	var videos []string
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f))
		if videoExts[ext] {
			videos = append(videos, f)
		}
	}
	sort.Strings(videos)

	for _, v := range videos {
		name := filepath.Base(v)
		matches := epRegex.FindAllStringSubmatch(name, -1)
		for _, m := range matches {
			if num, err := strconv.Atoi(m[1]); err == nil && num == episode {
				return v, nil
			}
		}
	}

	if episode > 0 && episode <= len(videos) {
		return videos[episode-1], nil
	}

	return "", fmt.Errorf("episode %d not found in %s", episode, targetDir)
}
