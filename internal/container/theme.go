package container

import (
	"bytes"
	"context"
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/theme"
)

// The theme of the course's IDE (DECISIONS.md, entry 35): code-server's workbench in the theme of
// the interface, dark or light. The image's settings, which its start script copies into the user's
// data at each start, set the dark one in the kits of the binary, and in one of the learner's own any
// or none; where they are not of the theme in use, gradus writes the settings with its workbench over
// them by docker exec, once code-server answers and before the page is told the
// container runs, so that the workbench opens in it. A theme chosen while the container runs is
// written the same way, into every container that runs, at once: a window of the IDE takes it when
// it loads, as the lesson's page loads it again when the learner comes back to it from the page of
// the settings. code-server does not turn a window already open, whose settings it does not watch
// (entry 35). The image is not changed, and is not built again.

// paintScript writes its stdin over the file its first argument names: into a file beside it first,
// then in its place, so that code-server never reads half of it; with umask 022, as the start
// script's copy has it — docker exec starts it with 0000.
const paintScript = `umask 022 && cat > "$1.gradus" && mv -f "$1.gradus" "$1"`

// paintLimit is how long one write of the settings may take; a variable, so that a test need not
// wait as long.
var paintLimit = 10 * time.Second

// chosenTheme is the theme of the interface in use: the dark, with none given.
func (m *Manager) chosenTheme() string {
	if m.theme == nil {
		return theme.Dark
	}
	return m.theme()
}

// paint writes the theme in use into the IDE of the container, unless the IDE is in it already, or
// the kit's web interface is not code-server: into its user's settings.json, where the kit says. One
// write at a time for each container, the theme read under it, so that the last write is of the last
// theme. A write that fails leaves the IDE in the theme it had, for the next change or start: the
// theme is no reason to stop a lesson.
func (m *Manager) paint(b *box) {
	ide := b.kit.Container.CodeServer
	if ide == nil {
		return
	}
	b.paintMu.Lock()
	defer b.paintMu.Unlock()
	chosen := m.chosenTheme()
	if chosen == b.painted {
		return
	}
	content, err := image.IDESettings(b.kit, chosen)
	if err != nil {
		return
	}
	// Nothing is written yet: the image's own settings are there, which may be of the theme already.
	if own, _ := b.kit.Image.File(image.SettingsFile); b.painted == "" && bytes.Equal(content, own) {
		return
	}
	ctx, cancel := context.WithTimeout(b.ctx, paintLimit)
	defer cancel()
	cmd, err := m.cli.Command(ctx, nil,
		"exec", "-i", "--user", strconv.Itoa(m.uid)+":"+strconv.Itoa(m.gid), b.name,
		"sh", "-c", paintScript, "sh", ide.Settings,
	)
	if err != nil {
		return
	}
	cmd.Stdin = bytes.NewReader(content)
	if cmd.Run() == nil {
		b.painted = chosen
	}
}

// Repaint writes the theme in use into the IDE of every course whose container runs, in the
// background: the page that chose it does not wait for the IDE. A container that starts meanwhile
// is written as it comes to run. A window of the IDE takes the theme when it loads next.
func (m *Manager) Repaint() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ending() {
		return
	}
	for _, c := range m.courses {
		b := c.box
		if b == nil || b.state.State != Running || b.stopping || b.ended {
			continue
		}
		m.running.Add(1)
		go func() {
			defer m.running.Done()
			m.paint(b)
		}()
	}
}
