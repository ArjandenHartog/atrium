package bridges

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"maunium.net/go/mautrix/bridgev2"

	"github.com/IAMichan/atrium/core/internal/model"
)

// Some networks have places with many chats in them, such as Discord servers. Nobody wants all
// of those in their inbox, so the user picks which ones come in.
//
// The Discord connector offers that choice as routes on the bridge's "provisioning" web server.
// Atrium has no such server: the router below exists in memory only and is called in process, so
// nothing listens anywhere.

// provisioning collects the routes a connector registers.
type provisioning struct {
	mx     *localMX
	router *http.ServeMux
}

var (
	_ bridgev2.MatrixConnectorWithProvisioning = (*localMX)(nil)
	_ bridgev2.IProvisioningAPI                = (*provisioning)(nil)
)

type provisioningLogin struct{}

func (mx *localMX) GetProvisioning() bridgev2.IProvisioningAPI { return mx.prov }

func (p *provisioning) GetRouter() *http.ServeMux { return p.router }

func (p *provisioning) GetUser(r *http.Request) *bridgev2.User {
	user, err := p.mx.br.GetExistingUserByMXID(r.Context(), userMXID)
	if err != nil {
		return nil
	}
	return user
}

func (p *provisioning) GetExplicitLoginForRequest(w http.ResponseWriter, r *http.Request) (*bridgev2.UserLogin, bool) {
	login, _ := r.Context().Value(provisioningLogin{}).(*bridgev2.UserLogin)
	if login == nil {
		http.Error(w, `{"error":"no account"}`, http.StatusForbidden)
	}
	return login, login == nil
}

func (p *provisioning) GetLoginForRequest(w http.ResponseWriter, r *http.Request) *bridgev2.UserLogin {
	login, _ := p.GetExplicitLoginForRequest(w, r)
	return login
}

// memoryResponse is the answer of a route that was called in process.
type memoryResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *memoryResponse) Header() http.Header { return w.header }
func (w *memoryResponse) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}
func (w *memoryResponse) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return w.body.Write(b)
}

// call runs one of the connector's own routes for an account and reads the JSON answer into out.
func (p *provisioning) call(ctx context.Context, login *bridgev2.UserLogin, method, path string, out any) error {
	req, err := http.NewRequestWithContext(context.WithValue(ctx, provisioningLogin{}, login), method, path, http.NoBody)
	if err != nil {
		return err
	}
	w := &memoryResponse{header: http.Header{}}
	p.router.ServeHTTP(w, req)
	if w.status >= 300 {
		var failed struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(w.body.Bytes(), &failed) != nil || failed.Error == "" {
			failed.Error = "the network did not accept this"
		}
		return fmt.Errorf("%s", failed.Error)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(w.body.Bytes(), out)
}

// hasSpaces tells which networks let the user pick their places.
func hasSpaces(network string) bool { return network == "discord" }

// Spaces lists the places of an account, such as Discord servers, and which ones come in. The
// list is empty on a network that has none.
func (m *Manager) Spaces(ctx context.Context, accountID string) ([]model.Space, error) {
	nb, ul, err := m.connectedLogin(ctx, accountID)
	if err != nil {
		return nil, err
	}
	out := []model.Space{}
	if !hasSpaces(nb.network) {
		return out, nil
	}
	var resp struct {
		Guilds []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Bridged   bool   `json:"bridged"`
			Available bool   `json:"available"`
		} `json:"guilds"`
	}
	if err = nb.mx.prov.call(ctx, ul, http.MethodGet, "/v1/guilds", &resp); err != nil {
		return nil, err
	}
	for _, g := range resp.Guilds {
		if g.Available || g.Bridged {
			out = append(out, model.Space{ID: strings.TrimPrefix(g.ID, "*"), Name: firstNonEmpty(g.Name, "Unnamed server"), On: g.Bridged})
		}
	}
	slices.SortFunc(out, func(a, b model.Space) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

// SetSpace brings the chats of a place in, or takes them out again. Taking them out removes them
// here only; nothing changes on the network. The chats follow in the background.
func (m *Manager) SetSpace(ctx context.Context, accountID, spaceID string, on bool) error {
	spaces, err := m.Spaces(ctx, accountID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(spaces, func(s model.Space) bool { return s.ID == spaceID })
	if i < 0 {
		return fmt.Errorf("this account is not in that server")
	}
	if spaces[i].On == on {
		return nil
	}
	nb, ul, err := m.connectedLogin(ctx, accountID)
	if err != nil {
		return err
	}
	method := http.MethodPost
	if !on {
		method = http.MethodDelete
	}
	return nb.mx.prov.call(ctx, ul, method, "/v1/guilds/"+url.PathEscape(spaceID), nil)
}
