package main

// Manga Reader's package-specific health check. Other profiles supply their
// own fixed, reviewed probe; the transaction engine is shared.
import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func probeMangaReader(app string) error {
	runtime := filepath.Join(app, "runtime")
	compat := filepath.Join(runtime, "compat")
	service := filepath.Join(runtime, "hakuneko-service")
	node := filepath.Join(service, "runtime")
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	for _, args := range [][]string{
		{filepath.Join(compat, "ld-linux-armhf.so.3"), "--inhibit-cache", "--library-path", compat + ":" + runtime, filepath.Join(runtime, "manga-reader"), "--check"},
		{filepath.Join(node, "ld-linux-armhf.so.3"), "--inhibit-cache", "--library-path", node, filepath.Join(node, "node"), "--check", filepath.Join(service, "server.mjs")},
	} {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
		data, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintln(os.Stderr, strings.TrimSpace(string(data)))
			return err
		}
	}
	// Run the bundled service locally with disposable state; never touch
	// the owner's library, favorites or usual cache during a probe.
	scratch, err := os.MkdirTemp("/tmp", "kindle-package-probe-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	ready := filepath.Join(scratch, "ready")
	cmd := exec.CommandContext(ctx, filepath.Join(node, "ld-linux-armhf.so.3"),
		"--inhibit-cache", "--library-path", node, filepath.Join(node, "node"),
		"--max-old-space-size=150", "--v8-pool-size=2", filepath.Join(service, "server.mjs"))
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C",
		"HAKUNEKO_CACHE=" + filepath.Join(scratch, "cache"),
		"HAKUNEKO_FAVORITES_DIR=" + filepath.Join(scratch, "favorites"),
		"KINDLE_LIBRARY=" + filepath.Join(scratch, "library"), "HAKUNEKO_READY=" + ready}
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	stopped := make(chan error, 1)
	go func() { stopped <- cmd.Wait() }()
	timer := time.NewTicker(250 * time.Millisecond)
	defer timer.Stop()
	for {
		select {
		case err := <-stopped:
			return fmt.Errorf("Lokaler Dienst wurde vor Bereitschaft beendet: %v", err)
		case <-ctx.Done():
			<-stopped
			return errors.New("Lokaler Dienst antwortet nicht")
		case <-timer.C:
			if exists(ready) {
				_ = cmd.Process.Kill()
				<-stopped
				return nil
			}
		}
	}
}
