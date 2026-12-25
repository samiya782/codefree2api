package lines

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return stdout.String(), nil
}

func insideWorkTree(ctx context.Context, dir string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return false, fmt.Errorf("git 不可用")
		}
		return false, nil
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

func remoteURLs(ctx context.Context, dir string) ([]string, error) {
	ok, err := insideWorkTree(ctx, dir)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotRepo
	}
	namesOut, err := git(ctx, dir, "remote")
	if err != nil {
		return nil, errNoRemote
	}
	seen := map[string]struct{}{}
	var urls []string
	for _, name := range strings.Fields(namesOut) {
		url, err := git(ctx, dir, "remote", "get-url", name)
		if err != nil {
			return nil, errNoRemote
		}
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}
		if _, ok := seen[url]; ok {
			continue
		}
		seen[url] = struct{}{}
		urls = append(urls, url)
	}
	if len(urls) == 0 {
		return nil, errNoRemote
	}
	return urls, nil
}

// spaceGitURL follows the CodeFree Space extension's getGitRemoteUrls:
// HTTP(S) credentials, query and fragment are removed, and an SSH user is kept.
func spaceGitURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if strings.EqualFold(u.Scheme, "ssh") {
		if u.User != nil {
			u.User = url.User(u.User.Username())
		}
	} else {
		u.User = nil
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// pluginGitURL follows the VS Code plugin's getGitRemoteUrls: trim the value
// and remove the port from HTTP(S) URLs. The plugin keeps HTTP userinfo.
func pluginGitURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (!strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")) || u.Port() == "" {
		return raw
	}
	host := u.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	u.Host = host
	return u.String()
}

func normalizeRemotes(urls []string, normalize func(string) string) []string {
	seen := make(map[string]struct{}, len(urls))
	out := make([]string, 0, len(urls))
	for _, raw := range urls {
		value := normalize(raw)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	if len(out) == 0 {
		return urls
	}
	return out
}
