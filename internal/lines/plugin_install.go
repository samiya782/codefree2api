package lines

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

const pluginExtensionPrefix = "srdcloud.srd-copilot-vscode-"

var pluginVersionRE = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// installedPluginVersion finds the highest installed CodeFree VS Code plugin
// version. It returns "" when no extension folder has a usable package.json.
func installedPluginVersion(dirs []string) string {
	if dirs == nil {
		dirs = defaultExtensionDirs()
	}
	best := ""
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || !strings.HasPrefix(entry.Name(), pluginExtensionPrefix) {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, entry.Name(), "package.json"))
			if err != nil {
				continue
			}
			var meta struct {
				Version string `json:"version"`
			}
			if json.Unmarshal(raw, &meta) != nil {
				continue
			}
			version := strings.TrimSpace(meta.Version)
			if !pluginVersionRE.MatchString(version) {
				continue
			}
			if best == "" || comparePluginVersion(version, best) > 0 {
				best = version
			}
		}
	}
	return best
}

func defaultExtensionDirs() []string {
	var dirs []string
	if env := strings.TrimSpace(os.Getenv("VSCODE_EXTENSIONS")); env != "" {
		dirs = append(dirs, env)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, rel := range []string{
			".vscode/extensions",
			".vscode-insiders/extensions",
			".vscode-server/extensions",
			".vscode-server-insiders/extensions",
			".cursor/extensions",
			".windsurf/extensions",
			".codefree-ide/extensions",
		} {
			dirs = append(dirs, filepath.Join(home, rel))
		}
	}
	if appdata := strings.TrimSpace(os.Getenv("APPDATA")); appdata != "" {
		dirs = append(dirs, filepath.Join(appdata, "CodeFree", "extensions"))
	}
	if runtime.GOOS == "linux" {
		for _, pattern := range []string{
			"/mnt/[a-z]/Users/*/.vscode/extensions",
			"/mnt/[a-z]/Users/*/.vscode-insiders/extensions",
			"/mnt/[a-z]/Users/*/.vscode-server/extensions",
			"/mnt/[a-z]/Users/*/AppData/Roaming/CodeFree/extensions",
		} {
			matches, _ := filepath.Glob(pattern)
			dirs = append(dirs, matches...)
		}
	}
	return dirs
}

func comparePluginVersion(a, b string) int {
	ma, mb := pluginVersionRE.FindStringSubmatch(a), pluginVersionRE.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return strings.Compare(a, b)
	}
	for i := 1; i <= 3; i++ {
		na, _ := strconv.Atoi(ma[i])
		nb, _ := strconv.Atoi(mb[i])
		if na > nb {
			return 1
		}
		if na < nb {
			return -1
		}
	}
	return 0
}
