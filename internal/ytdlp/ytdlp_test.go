package ytdlp

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestParseProgress(t *testing.T) {
	p, ok := parseProgress("mindful-yt-progress downloading 140 1048576 NA 4194304 2097152.5 2", []string{"299", "140"})
	want := Progress{Part: 2, Parts: 2, FormatID: "140", Done: 1048576, Total: 4194304, Speed: 2097152.5, ETA: 2}
	if !ok || p != want {
		t.Errorf("got %+v, %v", p, ok)
	}
	if _, ok := parseProgress("mindful-yt-progress garbage", nil); ok {
		t.Error("garbage was accepted")
	}
}

func TestParseDoneKeepsSpacesInPath(t *testing.T) {
	h, path := parseDone(`mindful-yt-done 1080 C:\Videos\Tom & Jerry [abc] 1080p.mp4`)
	if h != 1080 || path != `C:\Videos\Tom & Jerry [abc] 1080p.mp4` {
		t.Errorf("got %d, %q", h, path)
	}
}

func TestCommandKeepsTheProxyPasswordOffTheCommandLine(t *testing.T) {
	proxyURL := "http://mindful-yt:s3cret@127.0.0.1:1234"
	cmd := Command(context.Background(), "yt-dlp", proxyURL, "-J", "https://www.youtube.com/watch?v=x")
	for _, arg := range cmd.Args {
		if strings.Contains(arg, "s3cret") {
			t.Fatalf("password in argv: %q", cmd.Args)
		}
	}
	if !slices.Contains(cmd.Args, "--config-locations") || !slices.Contains(cmd.Args, "-") {
		t.Errorf("yt-dlp isn't told to read its config from stdin: %q", cmd.Args)
	}
	stdin, _ := io.ReadAll(cmd.Stdin)
	if string(stdin) != "--proxy "+proxyURL+"\n" {
		t.Errorf("stdin: %q", stdin)
	}
}

func TestErrorFromPicksLastErrorLine(t *testing.T) {
	stderr := "WARNING: something\nERROR: first\nERROR: [youtube] abc: Video unavailable\n"
	if got := errorFrom(stderr, errors.New("exit 1")).Error(); got != "ERROR: [youtube] abc: Video unavailable" {
		t.Errorf("got %q", got)
	}
	if got := errorFrom("", errors.New("exit 1")).Error(); got != "yt-dlp failed: exit 1" {
		t.Errorf("got %q", got)
	}
}

func TestBotCheckGetsAdviceThatWorksInMindfulYt(t *testing.T) {
	// As yt-dlp 2026.11.23 printed it, curly apostrophe and all.
	stderr := "ERROR: [youtube] Y2M2Dgmm958: Sign in to confirm you’re not a bot. Use --cookies-from-browser or " +
		"--cookies for the authentication. See  https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp  " +
		"for how to manually pass cookies.\n"
	got := errorFrom(stderr, errors.New("exit 1")).Error()
	if !strings.HasPrefix(got, "ERROR: [youtube] Y2M2Dgmm958: Sign in to confirm you’re not a bot. ") ||
		strings.Contains(got, "cookies") || !strings.Contains(got, "Try again") {
		t.Errorf("got %q", got)
	}
}
