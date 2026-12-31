package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/kvkenyon/slack-rex/internal/rpc"
	"github.com/kvkenyon/slack-rex/internal/store"
)

func historyTS(i int) string { return fmt.Sprintf("1700000%03d.000100", i) }

// slackHistory serves messages 0..n-1 through conversations.history, at most maxPage at a time.
func slackHistory(n, maxPage int, down *bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.URL.Path != "/conversations.history" {
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
			return
		}
		if *down {
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "internal_error"})
			return
		}
		limit, _ := strconv.Atoi(r.Form.Get("limit"))
		page, more := []map[string]any{}, false
		for i := n - 1; i >= 0; i-- {
			ts := historyTS(i)
			if ts > r.Form.Get("latest") || (ts == r.Form.Get("latest") && r.Form.Get("inclusive") != "true") {
				continue
			}
			if len(page) == min(limit, maxPage) {
				more = true
				break
			}
			page = append(page, map[string]any{"ts": ts, "user": "U2", "text": "m" + strconv.Itoa(i)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "messages": page, "has_more": more})
	})
}

func cacheHistory(t *testing.T, st *store.Store, from, to int) {
	t.Helper()
	for i := from; i < to; i++ {
		if err := st.UpsertMessage(store.Message{TeamID: "T1", ChannelID: "C1", TS: historyTS(i), UserID: "U2", Text: "cached"}); err != nil {
			t.Fatal(err)
		}
	}
}

func before(t *testing.T, d *Daemon, i, limit int, cached bool) (rpc.MessagesBeforeResult, error) {
	t.Helper()
	raw, _ := json.Marshal(rpc.MessagesBeforeParams{TeamID: "T1", Channel: "C1", Before: historyTS(i), Limit: limit, Cached: cached})
	v, err := d.handleRPC(context.Background(), "messages_before", raw)
	if err != nil {
		return rpc.MessagesBeforeResult{}, err
	}
	return v.(rpc.MessagesBeforeResult), nil
}

func wantRange(t *testing.T, msgs []store.Message, from, to int) {
	t.Helper()
	if len(msgs) != to-from {
		t.Fatalf("got %d messages, want %d..%d", len(msgs), from, to-1)
	}
	for i, m := range msgs {
		if m.TS != historyTS(from+i) {
			t.Fatalf("message %d is %s, want %s", i, m.TS, historyTS(from+i))
		}
	}
}

func TestMessagesBeforePagesToTheStart(t *testing.T) {
	down := false
	d, st, _ := newTestDaemon(t, slackHistory(50, 100, &down))
	cacheHistory(t, st, 40, 50)

	res, err := before(t, d, 40, 25, false)
	if err != nil {
		t.Fatal(err)
	}
	wantRange(t, res.Messages, 15, 40)
	if !res.HasMore || res.Messages[0].AuthorName != "Alice" {
		t.Fatalf("hasMore=%v author=%q", res.HasMore, res.Messages[0].AuthorName)
	}

	res, err = before(t, d, 15, 25, false)
	if err != nil {
		t.Fatal(err)
	}
	wantRange(t, res.Messages, 0, 15)
	if res.HasMore {
		t.Fatal("reached the first message but HasMore is true")
	}
}

// Old cached messages (say, from a search jump) must not be shown next to a page
// when messages between them are missing.
func TestMessagesBeforeFillsCacheHoles(t *testing.T) {
	down := false
	d, st, _ := newTestDaemon(t, slackHistory(50, 10, &down)) // Slack sends short pages
	cacheHistory(t, st, 0, 5)
	cacheHistory(t, st, 40, 50)

	res, err := before(t, d, 40, 25, false)
	if err != nil {
		t.Fatal(err)
	}
	wantRange(t, res.Messages, 30, 40)
	if !res.HasMore {
		t.Fatal("Slack has more messages but HasMore is false")
	}
}

func TestMessagesBeforeWithoutSlack(t *testing.T) {
	down := true
	d, st, _ := newTestDaemon(t, slackHistory(50, 100, &down))
	cacheHistory(t, st, 30, 50)

	res, err := before(t, d, 40, 25, false)
	if err != nil {
		t.Fatal(err)
	}
	wantRange(t, res.Messages, 30, 40)
	if !res.HasMore {
		t.Fatal("the cache can't tell that nothing is older")
	}
	if _, err := before(t, d, 30, 25, false); err == nil {
		t.Fatal("want an error when Slack fails and nothing is cached")
	}

	res, err = before(t, d, 30, 25, true)
	if err != nil || len(res.Messages) != 0 || res.HasMore {
		t.Fatalf("cached-only read: %+v, %v", res, err)
	}
}
