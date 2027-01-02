package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
)

var (
	urlRegex        = regexp.MustCompile("https?://[^[:space:]]+")
	ansiEscapeRegex = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;;[^\x07]*\x07")
)

func hasNotGraphicCharacters(pS string) bool {
	for _, c := range pS {
		if !unicode.IsPrint(c) {
			return true
		}
	}
	return false
}

func hasInvalidMessageChars(pS string) bool {
	for _, c := range pS {
		if !unicode.IsPrint(c) && c != '\n' {
			return true
		}
	}
	return false
}

func isValidFileName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, `/\`) {
		return false
	}
	return !hasNotGraphicCharacters(name)
}

func sanitizeSingleLine(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if unicode.IsPrint(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func stripRandomSuffix(fileName string) string {
	base := filepath.Base(fileName)
	ext := filepath.Ext(base)
	if len(ext) == 17 {
		trimmed := strings.TrimSuffix(base, ext)
		if isValidFileName(trimmed) {
			return trimmed
		}
	}
	return base
}

func parsePublisherPayload(raw string) (text string, fileName string, isFile bool) {
	if strings.HasPrefix(raw, filesharerMsgPrefix) {
		name := strings.TrimPrefix(raw, filesharerMsgPrefix)
		if isValidFileName(name) {
			return "", name, true
		}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\t", "    ")

	if hasInvalidMessageChars(normalized) {
		return "<binary data>", "", false
	}
	return normalized, "", false
}

func plainColsRange(plainLine, substr string) (int, int, bool) {
	idx := strings.Index(plainLine, substr)
	if idx == -1 {
		return 0, 0, false
	}
	start := lipgloss.Width(plainLine[:idx])
	end := start + lipgloss.Width(substr)
	return start, end, true
}

func shortKeyFingerprint(key string) string {
	k := strings.TrimSpace(key)
	if len(k) <= 17 {
		return k
	}
	return k[:11] + "…" + k[len(k)-5:]
}

func truncateText(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if w+rw > maxWidth-1 {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteRune('…')
	return b.String()
}

func wrapLongString(s string, width int) string {
	if width <= 0 || s == "" {
		return s
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		if r == '\n' {
			b.WriteRune('\n')
			col = 0
			continue
		}
		rw := lipgloss.Width(string(r))
		if col+rw > width {
			b.WriteRune('\n')
			col = 0
		}
		b.WriteRune(r)
		col += rw
	}
	return b.String()
}

func copyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("clip")
	case "darwin":
		cmd = exec.Command("pbcopy")
	default:
		if _, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.Command("wl-copy")
		} else if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		}
	}

	if cmd != nil {
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}

	// Fallback на OSC 52 (актуально для SSH/headless-сессий без xclip/wl-copy)
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	if tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0); err == nil {
		defer tty.Close()
		_, err = fmt.Fprintf(tty, "\x1b]52;c;%s\x07", encoded)
		return err
	}
	return errors.New("clipboard utility not found")
}

func formatMessage(sender, text, timestamp, statusText string, senderSt, linkSt, timeSt lipgloss.Style) string {
	styledText := urlRegex.ReplaceAllStringFunc(text, func(rawURL string) string {
		cleanURL := strings.TrimRight(rawURL, ".,!?;:")
		suffix := rawURL[len(cleanURL):]
		return linkSt.Render(cleanURL) + suffix
	})
	meta := fmt.Sprintf("[%s %s] ", timestamp, statusText)
	prefix := timeSt.Render(meta) + senderSt.Render(sender+": ")
	lines := strings.Split(styledText, "\n")
	if len(lines) == 1 {
		return prefix + lines[0]
	}
	var b strings.Builder
	b.WriteString(prefix + "|")
	for _, line := range lines {
		b.WriteString("\n" + line)
	}
	return b.String()
}

// applyOSC8ToLine оборачивает найденные URL в кликабельные OSC 8 ссылки уже после переноса строк
func applyOSC8ToLine(renderedLine string, linkSt lipgloss.Style) string {
	plainLine := stripANSI(renderedLine)
	if !urlRegex.MatchString(plainLine) {
		return renderedLine
	}
	return urlRegex.ReplaceAllStringFunc(renderedLine, func(rawURL string) string {
		// Убираем любые ANSI-последовательности, которые могли попасть в совпадение
		cleanRaw := stripANSI(rawURL)
		cleanURL := strings.TrimRight(cleanRaw, ".,!?;:")
		suffix := cleanRaw[len(cleanURL):]

		if cleanURL == "" || hasNotGraphicCharacters(cleanURL) {
			return rawURL
		}
		u, err := url.Parse(cleanURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return rawURL
		}
		rendered := linkSt.Render(cleanURL)
		return fmt.Sprintf("\x1b]8;;%s\x07%s\x1b]8;;\x07%s", cleanURL, rendered, suffix)
	})
}

func stripANSI(s string) string {
	return ansiEscapeRegex.ReplaceAllString(s, "")
}

func getURLAtPosition(renderedLine string, clickX int) string {
	plainLine := stripANSI(renderedLine)
	matches := urlRegex.FindAllStringIndex(plainLine, -1)
	for _, loc := range matches {
		rawURL := plainLine[loc[0]:loc[1]]
		cleanURL := strings.TrimRight(rawURL, ".,!?;:")
		startCol := lipgloss.Width(plainLine[:loc[0]])
		endCol := startCol + lipgloss.Width(cleanURL)
		if clickX >= startCol && clickX < endCol {
			return cleanURL
		}
	}
	return ""
}

func openBrowser(rawURL string) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return
	}
	if hasNotGraphicCharacters(rawURL) {
		return
	}

	safeURL := u.String()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", safeURL)
	case "darwin":
		cmd = exec.Command("open", safeURL)
	default:
		cmd = exec.Command("xdg-open", safeURL)
	}
	_ = cmd.Start()
}

func renderProgressBar(done, total, width int) string {
	if total <= 0 {
		total = 1
	}
	if done > total {
		done = total
	}
	filled := (done * width) / total
	if filled < 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}
