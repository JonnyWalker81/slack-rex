package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kvkenyon/slack-rex/internal/store"
)

func TestReactionInspector(t *testing.T) {
	m := NewModel(Options{})
	m.width, m.height = 60, 11
	m.activeChan = &store.Channel{TeamID: "T1", ID: "C1"}
	m.userByID = map[string]store.User{"U1": {TeamID: "T1", DisplayName: "Maya"}}
	m.focus = focusThread
	m.threadMsgs = []store.Message{{}, {TeamID: "T1", ChannelID: "C1", Text: "Reply", Reactions: []store.Reaction{{Name: "rocket", Count: 3, Users: []string{"U1", "U2"}}, {Name: "eyes", Count: 1}}}}
	m.threadIdx = 1
	m.handleKey(tea.KeyPressMsg{Code: 'R'})
	if m.modal != modalReactions {
		t.Fatal("inspector did not open")
	}
	view := m.renderReactions()
	for _, want := range []string{"Reply", "rocket", "Maya", "U2"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %s in %s", want, view)
		}
	}
	m.handleModalKey(tea.KeyPressMsg{Code: 'j'})
	if !strings.Contains(m.renderReactions(), "+1 more") {
		t.Fatal("missing partial list indicator")
	}
	m.height = 30
	if !strings.Contains(m.renderReactions(), "eyes") || m.reactions.offset != 0 {
		t.Fatal("resize did not reveal all groups")
	}
	m.handleModalKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.modal != modalNone || m.focus != focusThread || m.threadIdx != 1 {
		t.Fatal("lost reply selection")
	}
	m.threadIdx = 0
	m.handleMessageNavKey("R")
	if m.modal != modalNone || m.statusLine != "No reactions yet" {
		t.Fatal("expected empty state")
	}
}
