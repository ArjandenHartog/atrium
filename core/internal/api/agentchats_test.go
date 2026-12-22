package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAMichan/atrium/core/internal/agent"
	"github.com/IAMichan/atrium/core/internal/model"
)

type agentAnswer struct {
	ID, Status, Error string
	Message           *agent.Message
	Chats             []struct{ ID, Title string }
	Messages          []struct{ ID, From, Text string }
}

func TestAnAgentReadsAndWritesAsFarAsItMay(t *testing.T) {
	ts, dir := serveAgent(t)
	c := startMCP(t, dir)
	level := func(chats string) {
		t.Helper()
		if code := call(t, ts, "PUT", "/v1/agent-access", map[string]any{"enabled": true, "chats": chats}, nil); code != 200 {
			t.Fatalf("level %s: %d", chats, code)
		}
	}
	ask := func(name string, args map[string]string) (out agentAnswer, failed bool) {
		t.Helper()
		said, failed := c.tool(name, args)
		if !failed {
			if err := json.Unmarshal([]byte(said), &out); err != nil {
				t.Fatalf("%s: %q", name, said)
			}
		}
		return out, failed
	}
	count := func(chat, text string) (n int) {
		t.Helper()
		var list struct{ Messages []model.Message }
		call(t, ts, "GET", "/v1/messages?limit=200&chat_ids="+chat, nil, &list)
		for _, m := range list.Messages {
			if m.Text == text {
				n++
			}
		}
		return n
	}

	call(t, ts, "PUT", "/v1/agent-access", map[string]bool{"enabled": true}, nil)
	if _, failed := ask("list_chats", nil); !failed {
		t.Error("an agent that may only manage accounts can see chats")
	}

	level(agent.ChatsRead)
	found, _ := ask("list_chats", map[string]string{"query": "Sanne"})
	if len(found.Chats) == 0 {
		t.Fatal("no chat with Sanne")
	}
	chat := found.Chats[0].ID
	read, _ := ask("read_chat", map[string]string{"chat_id": chat, "limit": "3"})
	if len(read.Messages) != 3 || read.Messages[0].From == "" {
		t.Errorf("read_chat: %+v", read)
	}
	if hits, _ := ask("search_messages", map[string]string{"query": "lake house"}); len(hits.Messages) == 0 {
		t.Error("search_messages found nothing")
	}
	send := map[string]string{"chat_id": chat, "text": "Hello from the agent"}
	if _, failed := ask("send_message", send); !failed {
		t.Error("an agent that may only read can send")
	}

	// With a question: nothing goes out before the yes, and then exactly once.
	level(agent.ChatsAsk)
	answer := func(status string) {
		go func() {
			for range 100 {
				time.Sleep(20 * time.Millisecond)
				var open []agent.Request
				if call(t, ts, "GET", "/v1/agent-requests", nil, &open); len(open) == 0 {
					continue
				}
				if m := open[0].Message; m == nil || m.Text != send["text"] || m.ChatTitle != found.Chats[0].Title {
					t.Errorf("the person sees %+v", m)
				}
				if count(chat, send["text"]) != 0 {
					t.Error("it was sent before the yes")
				}
				call(t, ts, "POST", "/v1/agent-requests/"+open[0].ID, map[string]string{"status": status}, nil)
				return
			}
		}()
	}
	answer("declined")
	if out, failed := ask("send_message", send); failed || out.Status != agent.StatusDeclined || count(chat, send["text"]) != 0 {
		t.Errorf("declined: %+v", out)
	}
	answer("accepted")
	out, failed := ask("send_message", send)
	if failed || out.Status != agent.StatusDone || count(chat, send["text"]) != 1 {
		t.Errorf("accepted: %+v", out)
	}
	if code := call(t, ts, "POST", "/v1/agent-requests/"+out.ID, map[string]string{"status": "accepted"}, nil); code != 409 || count(chat, send["text"]) != 1 {
		t.Errorf("saying yes twice: %d", code)
	}

	level(agent.ChatsSend)
	send["text"] = "Without a question"
	if out, failed = ask("send_message", send); failed || out.Status != agent.StatusDone || count(chat, send["text"]) != 1 {
		t.Errorf("send: %+v", out)
	}
	file := filepath.Join(t.TempDir(), "plan.txt")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, failed = ask("send_file", map[string]string{"chat_id": chat, "path": file}); failed {
		t.Error("send_file failed")
	}
	for _, path := range []string{"plan.txt", `\\server\share\x`, "//server/share/x", filepath.Dir(file)} {
		if _, failed = ask("send_file", map[string]string{"chat_id": chat, "path": path}); !failed {
			t.Errorf("sent %q", path)
		}
	}
	for range 20 {
		_, failed = ask("send_message", send)
	}
	if !failed {
		t.Error("an agent can send without end")
	}
}

func TestTheCommandLine(t *testing.T) {
	ts, dir := serveAgent(t)
	run := func(args ...string) (string, int) {
		var out, errOut bytes.Buffer
		code := agent.RunCLI(context.Background(), dir, args, &out, &errOut)
		return out.String() + errOut.String(), code
	}
	if out, code := run("chats"); code != 1 || !strings.Contains(out, "Settings") {
		t.Errorf("while access is off: %d %q", code, out)
	}
	call(t, ts, "PUT", "/v1/agent-access", map[string]any{"enabled": true, "chats": "send"}, nil)
	if out, code := run("chats"); code != 0 || !strings.Contains(out, "Sunday football") {
		t.Errorf("chats: %d %q", code, out)
	}
	if out, code := run("read", "Sunday football", "5"); code != 0 || !strings.Contains(out, "Tom") {
		t.Errorf("read: %d %q", code, out)
	}
	if out, code := run("send", "Sunday football", "Count", "me", "in"); code != 0 || out != "OK\n" {
		t.Errorf("send: %d %q", code, out)
	}
	if out, _ := run("search", "count me in"); !strings.Contains(out, "me (Sunday football): Count me in") {
		t.Errorf("search: %q", out)
	}
	if out, code := run("send", "Sunday", "x"); code != 1 || !strings.Contains(out, "which chat") {
		t.Errorf("half a name is enough to send: %d %q", code, out)
	}
	if _, code := run("nonsense"); code != 2 {
		t.Errorf("an unknown command: %d", code)
	}
}
