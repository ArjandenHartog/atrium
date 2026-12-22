package bridges

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	instagram "go.mau.fi/mautrix-meta/pkg/igconnector"
	"go.mau.fi/mautrix-meta/pkg/messagix/responses"
	"go.mau.fi/mautrix-meta/pkg/messagix/types"
	"maunium.net/go/mautrix/bridgev2"

	"github.com/IAMichan/atrium/core/internal/model"
	"github.com/IAMichan/atrium/core/internal/store"
)

// Instagram stories. The connector only does messages, so Atrium asks for the stories itself over
// the connection of the account, with the two requests the website makes: who has a story, and the
// stories of those people. They become messages of one status chat per account, like the status
// updates of WhatsApp.
//
// It stays modest on purpose, because Instagram restricts accounts that ask a lot: at most once per
// storyEvery, a limited number of people, a pause between requests. Nobody is told that you looked,
// and what the sender meant to last a day is removed here after a day.

const (
	storyLife     = 24 * time.Hour
	storyEvery    = 10 * time.Minute // at most this often when the page is opened
	storyPoll     = time.Hour        // by itself, for the dot in the rail
	storyFirst    = time.Minute      // after the start, when the account has connected
	storyPeople   = 40
	storyBatch    = 8
	storyMax      = 60 << 20 // a larger file is left out
	storyPhotoMax = 2 << 20
	storyTitle    = "Instagram stories"
)

type story struct {
	id      string
	at      time.Time
	text    string
	url     string
	video   bool
	width   int
	height  int
	seconds float64
}

type storyPerson struct {
	id      string // the key for the next request
	person  string // the ID the connector knows them by, when it is told
	name    string
	photo   string // address of the profile photo
	stories []story
}

// storySource is where stories come from; tests have their own.
type storySource interface {
	people(ctx context.Context) ([]storyPerson, error)
	stories(ctx context.Context, ids []string) (map[string][]story, error)
}

type storyKeeper struct {
	mu   sync.Mutex
	last map[string]time.Time // account ID to the last request
	busy sync.Mutex
}

// RefreshStatuses gets new stories of every Instagram account, unless that happened just now. It
// returns when they are stored.
func (m *Manager) RefreshStatuses(ctx context.Context) error {
	return m.refreshStories(ctx, storyEvery)
}

func (m *Manager) watchStories(ctx context.Context) {
	wait := storyFirst
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if err := m.refreshStories(ctx, storyPoll/2); err != nil && ctx.Err() == nil {
			m.log.Warn().Err(err).Msg("Could not get the Instagram stories")
		}
		// Not on the minute: every copy of Atrium asking at the same moment looks like a robot.
		wait = storyPoll + rand.N(storyPoll/4)
	}
}

func (m *Manager) refreshStories(ctx context.Context, every time.Duration) error {
	m.stories.busy.Lock()
	defer m.stories.busy.Unlock()
	accounts, err := m.store.ListAccounts(ctx)
	if err != nil {
		return err
	}
	var problems []error
	for _, a := range accounts {
		if a.Network != "instagram" {
			continue
		}
		chat, err := m.storyChat(ctx, a.ID)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if err = m.dropOldStories(ctx, chat.ID, time.Now()); err != nil {
			problems = append(problems, err)
		}
		if a.State != model.StateConnected && a.State != model.StateBackfilling {
			continue
		}
		if !m.stories.due(a.ID, every, time.Now()) {
			continue
		}
		_, ul, err := m.connectedLogin(ctx, a.ID)
		if err != nil {
			continue
		}
		if src := instagramStories(ul); src != nil {
			if err = m.importStories(ctx, src, chat); err != nil {
				problems = append(problems, err)
			}
		}
	}
	return errors.Join(problems...)
}

func (k *storyKeeper) due(account string, every time.Duration, now time.Time) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if now.Sub(k.last[account]) < every {
		return false
	}
	if k.last == nil {
		k.last = map[string]time.Time{}
	}
	k.last[account] = now
	return true
}

func (m *Manager) storyChat(ctx context.Context, accountID string) (*model.Chat, error) {
	return m.store.ResolveChat(ctx, "!instagram.stories."+accountID+":"+ServerName, store.ChatMeta{
		AccountID: accountID, Network: "instagram", Kind: model.KindStatus, Title: storyTitle,
		ReadOnly: true, Caps: &model.ChatCapabilities{},
	})
}

func (m *Manager) importStories(ctx context.Context, src storySource, chat *model.Chat) error {
	people, err := src.people(ctx)
	if err != nil {
		return err
	}
	people = people[:min(len(people), storyPeople)]
	for batch := range slices.Chunk(people, storyBatch) {
		ids := make([]string, len(batch))
		for i, p := range batch {
			ids[i] = p.id
		}
		found, err := src.stories(ctx, ids)
		if err != nil {
			return err
		}
		for _, p := range batch {
			avatar := sync.OnceValue(func() string { return m.storyAvatar(ctx, p) })
			for _, s := range found[p.id] {
				if err = m.importStory(ctx, chat, p, avatar, s); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					m.log.Warn().Err(err).Msg("Left out an Instagram story")
				}
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(storyPause):
		}
	}
	return nil
}

var storyPause = 2 * time.Second

// storyAvatar gets the profile photo of someone with a story. It belongs to the story and goes with
// it: people whose stories you see do not become contacts.
func (m *Manager) storyAvatar(ctx context.Context, p storyPerson) string {
	if p.photo == "" {
		return ""
	}
	data, err := getStoryFile(ctx, p.photo, storyPhotoMax)
	if err != nil {
		m.log.Debug().Err(err).Msg("Left out a profile photo of an Instagram story")
		return ""
	}
	mid, size, err := m.media.Put(bytes.NewReader(data))
	if err == nil {
		err = m.store.PutMediaMeta(ctx, store.MediaMeta{ID: mid, Mime: http.DetectContentType(data), Name: "avatar", Size: size})
	}
	if err != nil {
		return ""
	}
	return mid
}

func getStoryFile(ctx context.Context, address string, limit int64) ([]byte, error) {
	if !storyURL(address) {
		return nil, errors.New("unexpected address of a photo")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, err
	}
	res, err := storyClient.Do(req)
	if err != nil {
		return nil, errors.New("could not download a photo") // the error would hold the address
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || res.StatusCode != http.StatusOK || int64(len(data)) > limit {
		return nil, fmt.Errorf("a photo could not be downloaded (%d)", res.StatusCode)
	}
	return data, nil
}

func (m *Manager) importStory(ctx context.Context, chat *model.Chat, p storyPerson, avatar func() string, s story) error {
	msgID := "mstory" + hashID(chat.AccountID, s.id)
	if s.url == "" || time.Since(s.at) >= storyLife {
		return nil
	}
	if _, err := m.store.GetMessage(ctx, msgID); err == nil {
		return nil // here already
	}
	att, err := m.fetchStory(ctx, s)
	if err != nil {
		return err
	}
	_, err = m.store.InsertMessage(ctx, store.NewMessage{
		ID: msgID, ChatID: chat.ID, SenderID: cmp.Or(p.person, "story:"+p.id), SenderName: p.name,
		Timestamp: s.at.UnixMilli(), Kind: "media", Text: capText(s.text), Attachments: []model.Attachment{*att}, SenderAvatar: avatar(),
	})
	return err
}

// storyHosts are the servers Instagram keeps media on. Another address in an answer is not followed.
var storyHosts = []string{".cdninstagram.com", ".fbcdn.net"}

func storyURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && slices.ContainsFunc(storyHosts, func(h string) bool { return strings.HasSuffix(u.Hostname(), h) })
}

var storyClient = &http.Client{
	Timeout:       2 * time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (m *Manager) fetchStory(ctx context.Context, s story) (*model.Attachment, error) {
	if !storyURL(s.url) {
		return nil, errors.New("unexpected address of a story")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, http.NoBody)
	if err != nil {
		return nil, err
	}
	res, err := storyClient.Do(req)
	if err != nil {
		return nil, errors.New("could not download a story") // the error would hold the address
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || res.ContentLength > storyMax {
		return nil, fmt.Errorf("a story could not be downloaded (%d, %d bytes)", res.StatusCode, res.ContentLength)
	}
	a := &model.Attachment{Kind: "image", Mime: "image/jpeg", Name: "story.jpg", Width: s.width, Height: s.height}
	if s.video {
		a.Kind, a.Mime, a.Name, a.DurationMS = "video", "video/mp4", "story.mp4", int(s.seconds*1000)
	}
	mid, size, _, err := m.ingest(max(res.ContentLength, 0), func(w io.Writer) (*bridgev2.FileStreamResult, error) {
		n, err := io.Copy(w, io.LimitReader(res.Body, storyMax+1))
		if err == nil && n > storyMax {
			err = errors.New("a story is too large")
		}
		return &bridgev2.FileStreamResult{MimeType: a.Mime, FileName: a.Name}, err
	})
	if err != nil {
		return nil, err
	}
	a.ID, a.Size = mid, size
	return a, m.store.PutMediaMeta(ctx, store.MediaMeta{ID: mid, Mime: a.Mime, Name: a.Name, Size: size})
}

// dropOldStories removes stories that are over, with their photos and videos.
func (m *Manager) dropOldStories(ctx context.Context, chatID string, now time.Time) error {
	media, err := m.store.DeleteMessagesBefore(ctx, chatID, now.Add(-storyLife).UnixMilli())
	if err != nil || len(media) == 0 {
		return err
	}
	unused, err := m.store.UnusedMedia(ctx)
	if err != nil {
		return err
	}
	for _, u := range unused {
		if slices.Contains(media, u.ID) {
			if err = m.media.Remove(u.ID); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			if err = m.store.DeleteMediaMeta(ctx, u.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

// --- the website's requests ---------------------------------------------------

type instagramSource struct{ ic *instagram.IGClient }

// instagramStories is nil for an account that cannot ask: not connected, or signed in as the
// mobile app, which uses other requests.
func instagramStories(ul *bridgev2.UserLogin) storySource {
	ic, ok := ul.Client.(*instagram.IGClient)
	if !ok || ic.Client == nil || ic.Client.HasNativeSession() {
		return nil
	}
	return instagramSource{ic}
}

func (s instagramSource) people(ctx context.Context) ([]storyPerson, error) {
	c := s.ic.Client.GetHTTP()
	h := c.BuildHeaders(true, false)
	h.Set("x-requested-with", "XMLHttpRequest")
	h.Set("referer", s.ic.Client.GetEndpoint("base_url"))
	h.Set("sec-fetch-dest", "empty")
	h.Set("sec-fetch-mode", "cors")
	h.Set("sec-fetch-site", "same-origin")
	_, body, err := c.MakeRequestOnce(ctx, "https://www.instagram.com/api/v1/feed/reels_tray/", http.MethodGet, h, nil, types.NONE)
	if err != nil {
		return nil, fmt.Errorf("ask who has a story: %w", err)
	}
	return parseTray(body)
}

func parseTray(body []byte) ([]storyPerson, error) {
	var tray struct {
		Tray []struct {
			ID       json.RawMessage `json:"id"`
			ReelType string          `json:"reel_type"`
			Muted    bool            `json:"muted"`
			Latest   int64           `json:"latest_reel_media"`
			User     *struct {
				FBID     json.RawMessage `json:"fbid_v2"`
				FullName string          `json:"full_name"`
				Username string          `json:"username"`
				Photo    string          `json:"profile_pic_url"`
			} `json:"user"`
		} `json:"tray"`
	}
	if err := json.Unmarshal(body, &tray); err != nil {
		return nil, errors.New("Instagram gave an answer about stories that Atrium does not understand") //nolint:staticcheck // a name
	}
	number := func(raw json.RawMessage) string { return strings.Trim(string(raw), `"`) }
	var out []storyPerson
	for _, t := range tray.Tray {
		id := number(t.ID)
		if _, err := strconv.ParseUint(id, 10, 64); err != nil || t.User == nil || t.Muted || (t.ReelType != "" && t.ReelType != "user_reel") {
			continue // live videos, highlights, ads and people you muted
		}
		p := storyPerson{id: id, name: cmp.Or(t.User.FullName, t.User.Username, "Instagram"), photo: t.User.Photo}
		if fbid := number(t.User.FBID); fbid != "" && fbid != "null" {
			p.person = fbid
		}
		out = append(out, p)
	}
	return out, nil
}

func (s instagramSource) stories(ctx context.Context, ids []string) (map[string][]story, error) {
	resp, err := s.ic.Client.FetchReel(ctx, ids, "")
	if err != nil {
		return nil, err
	}
	out := map[string][]story{}
	for id, reel := range resp.Reels {
		for _, item := range reel.Items {
			if st, ok := toStory(item); ok {
				out[id] = append(out[id], st)
			}
		}
	}
	return out, nil
}

func toStory(item *responses.ReelItem) (story, bool) {
	if item == nil || item.TakenAt <= 0 {
		return story{}, false
	}
	s := story{
		id: cmp.Or(item.Pk.String(), item.ID), at: time.Unix(int64(item.TakenAt), 0), text: item.Caption.Text,
		video: len(item.VideoVersions) > 0,
	}
	s.url, s.width, s.height, _ = responses.BestURL(item.VideoVersions, item.ImageVersions2)
	if s.video {
		s.seconds = item.VideoDuration
	}
	return s, s.id != "" && s.url != ""
}
