package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/kvkenyon/slack-rex/internal/store"
)

// Snapshot the selected message so background refreshes cannot move the inspector.
type reactionView struct {
	preview string
	rows    []string
	offset  int
}

func (m *Model) newReactionView(msg store.Message) reactionView {
	v := reactionView{preview: singleLinePreviewStr(sanitizeTerminalText(msg.Text), 72)}
	for _, r := range msg.Reactions {
		if len(v.rows) > 0 {
			v.rows = append(v.rows, "")
		}
		name := sanitizeTerminalText(r.Name)
		title := fmt.Sprintf("%s  :%s:  ·  %d", LookupEmoji(name), name, r.Count)
		v.rows = append(v.rows, m.styles.reactionPill.Render(title))
		for _, id := range r.Users {
			label := id
			if u, ok := m.userByID[id]; ok && (u.TeamID == "" || u.TeamID == msg.TeamID) {
				label = u.BestName()
			}
			v.rows = append(v.rows, "  "+singleLinePreviewStr(sanitizeTerminalText(label), 72))
		}
		if missing := r.Count - len(r.Users); missing > 0 {
			v.rows = append(v.rows, m.styles.subtle.Render(fmt.Sprintf("  +%d more (names unavailable)", missing)))
		}
	}
	return v
}

// Reserve four rows for the frame and padding, plus title, preview, gap and footer.
func (v *reactionView) scroll(delta, height int) {
	v.offset = min(max(0, v.offset+delta), max(0, len(v.rows)-max(1, height-8)))
}

func (m *Model) renderReactions() string {
	v := &m.reactions
	v.scroll(0, m.height)
	end := min(len(v.rows), v.offset+max(1, m.height-8))
	footer := "Esc close"
	if end-v.offset < len(v.rows) {
		footer = fmt.Sprintf("j/k scroll · Esc close   %d–%d of %d", v.offset+1, end, len(v.rows))
	}
	lines := []string{m.styles.header.Render("Reactions"), m.styles.subtle.Render(v.preview), ""}
	lines = append(lines, v.rows[v.offset:end]...)
	lines = append(lines, m.styles.subtle.Render(footer))
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, max(1, min(72, m.width-6)), "…")
	}
	return strings.Join(lines, "\n")
}
