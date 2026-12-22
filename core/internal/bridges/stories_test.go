package bridges

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mau.fi/mautrix-meta/pkg/messagix/responses"

	"github.com/IAMichan/atrium/core/internal/model"
)

func TestParseTray(t *testing.T) {
	people, err := parseTray([]byte(`{"tray":[
		{"id":101,"reel_type":"user_reel","user":{"pk":101,"username":"noor","full_name":"Noor Films","fbid_v2":"17841400","profile_pic_url":"https://a.cdninstagram.com/noor.jpg"}},
		{"id":"102","user":{"username":"kai","full_name":""}},
		{"id":103,"muted":true,"user":{"username":"quiet"}},
		{"id":"highlight:9","reel_type":"highlight_reel","user":{"username":"x"}},
		{"id":104,"reel_type":"user_reel"}
	],"status":"ok"}`))
	if err != nil || len(people) != 2 {
		t.Fatalf("got %+v %v", people, err)
	}
	if p := people[0]; p.id != "101" || p.person != "17841400" || p.name != "Noor Films" || p.photo != "https://a.cdninstagram.com/noor.jpg" {
		t.Errorf("first: %+v", p)
	}
	if p := people[1]; p.id != "102" || p.person != "" || p.name != "kai" {
		t.Errorf("second: %+v", p)
	}
	if _, err = parseTray([]byte("<html>sign in</html>")); err == nil {
		t.Error("a web page was taken for an answer")
	}
}

func TestToStory(t *testing.T) {
	var item responses.ReelItem
	if err := json.Unmarshal([]byte(`{"pk":"55","taken_at":1700000000,"video_duration":7.5,"caption":{"text":"Hi"},
		"image_versions2":{"candidates":[{"width":720,"height":1280,"url":"https://a.cdninstagram.com/p.jpg"}]},
		"video_versions":[{"width":480,"height":852,"url":"https://a.cdninstagram.com/s.mp4"},{"width":720,"height":1280,"url":"https://a.cdninstagram.com/b.mp4"}]}`), &item); err != nil {
		t.Fatal(err)
	}
	s, ok := toStory(&item)
	if !ok || !s.video || s.url != "https://a.cdninstagram.com/b.mp4" || s.seconds != 7.5 || s.text != "Hi" || s.id != "55" {
		t.Errorf("got %+v %v", s, ok)
	}
	if _, ok = toStory(nil); ok {
		t.Error("nothing became a story")
	}
}

func TestStoryURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://scontent-ams2-1.cdninstagram.com/v/x.jpg?a=b": true, "https://video.xx.fbcdn.net/v.mp4": true,
		"http://scontent.cdninstagram.com/x.jpg": false, "https://cdninstagram.com.example.org/x": false, "https://127.0.0.1/x": false, "": false,
	} {
		if storyURL(raw) != want {
			t.Errorf("%q: got %v", raw, !want)
		}
	}
}

type fakeStories struct {
	list  []storyPerson
	reels map[string][]story
	asked int
	err   error
}

func (f *fakeStories) people(context.Context) ([]storyPerson, error) { f.asked++; return f.list, f.err }
func (f *fakeStories) stories(_ context.Context, ids []string) (map[string][]story, error) {
	out := map[string][]story{}
	for _, id := range ids {
		out[id] = f.reels[id]
	}
	return out, nil
}

func TestStoriesComeAndGo(t *testing.T) {
	m, st, _, account := startFake(t)
	ctx := context.Background()
	downloads := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads++
		if r.URL.Path == "/gone.jpg" {
			w.WriteHeader(http.StatusGone)
			return
		}
		_, _ = w.Write([]byte("photo " + r.URL.Path))
	}))
	defer srv.Close()
	oldHosts, oldClient, oldPause := storyHosts, storyClient, storyPause
	storyHosts, storyClient, storyPause = []string{"127.0.0.1"}, srv.Client(), 0
	defer func() { storyHosts, storyClient, storyPause = oldHosts, oldClient, oldPause }()

	chat, err := m.storyChat(ctx, account)
	if err != nil || chat.Kind != model.KindStatus || !chat.ReadOnly {
		t.Fatalf("got %+v %v", chat, err)
	}
	now := time.Now()
	src := &fakeStories{
		list: []storyPerson{{id: "1", name: "Noor", person: "17841", photo: srv.URL + "/noor.jpg"}, {id: "2", name: "Kai"}},
		reels: map[string][]story{
			"1": {{id: "a", at: now.Add(-23 * time.Hour), url: srv.URL + "/a.jpg"}, {id: "old", at: now.Add(-25 * time.Hour), url: srv.URL + "/old.jpg"}},
			"2": {{id: "b", at: now.Add(-time.Hour), url: srv.URL + "/b.mp4", video: true, seconds: 3}, {id: "c", at: now, url: srv.URL + "/gone.jpg"}},
		},
	}
	for range 2 { // the second time everything is known
		if err = m.importStories(ctx, src, chat); err != nil {
			t.Fatal(err)
		}
	}
	msgs, _, _ := st.ListMessages(ctx, []string{chat.ID}, 0, 50)
	if len(msgs) != 2 || msgs[0].Sender.Name != "Noor" || msgs[0].Sender.ID != "17841" || msgs[1].Sender.ID != "story:2" || msgs[1].Attachments[0].Kind != "video" {
		t.Fatalf("got %+v", msgs)
	}
	face := msgs[0].Sender.AvatarURL
	if face == "" || msgs[1].Sender.AvatarURL != "" {
		t.Errorf("profile photos: %q and %q", face, msgs[1].Sender.AvatarURL)
	}
	if downloads != 5 { // a, b, a face and twice the one that is gone
		t.Errorf("%d downloads", downloads)
	}
	if ch, _ := st.GetChat(ctx, chat.ID); ch.UnreadCount != 0 {
		t.Errorf("stories count as unread: %d", ch.UnreadCount)
	}
	if contacts, _ := st.ListContacts(ctx, "", 100); len(contacts) != 0 {
		t.Errorf("people with a story became contacts: %d", len(contacts))
	}
	first := msgs[0].Attachments[0].ID
	if err = m.dropOldStories(ctx, chat.ID, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if msgs, _, _ = st.ListMessages(ctx, []string{chat.ID}, 0, 50); len(msgs) != 1 || msgs[0].Sender.Name != "Kai" {
		t.Errorf("after a day: %+v", msgs)
	}
	if _, err = m.media.Read(first); err == nil {
		t.Error("the photo of a story that is over is still here")
	}
	if _, err = m.media.Read(strings.TrimPrefix(face, "/v1/media/")); err == nil {
		t.Error("the profile photo is still here")
	}
	src.err = errors.New("no")
	if err = m.importStories(ctx, src, chat); err == nil {
		t.Error("the problem was not reported")
	}
}

func TestStoriesAreNotAskedOften(t *testing.T) {
	var k storyKeeper
	now := time.Now()
	for i, c := range []struct {
		after time.Duration
		want  bool
	}{{0, true}, {time.Minute, false}, {storyEvery, true}} {
		if got := k.due("a", storyEvery, now.Add(c.after)); got != c.want {
			t.Errorf("%d: got %v", i, got)
		}
	}
	if !k.due("b", storyEvery, now) {
		t.Error("one account holds up another")
	}
}
