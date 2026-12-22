package api

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

func (s *Server) members(_ http.ResponseWriter, r *http.Request) (any, error) {
	chat, err := s.Store.GetChat(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return s.Backend.Members(r.Context(), chat)
}

func (s *Server) accountPeople(_ http.ResponseWriter, r *http.Request) (any, error) {
	acc, err := s.Store.GetAccount(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return s.Backend.AccountPeople(r.Context(), acc.ID)
}

func (s *Server) findPerson(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Identifier string `json:"identifier"`
	}
	if err := decode(w, r, &in); err != nil {
		return nil, err
	}
	in.Identifier = strings.TrimSpace(in.Identifier)
	if in.Identifier == "" || len(in.Identifier) > 200 {
		return nil, badRequest("Give a phone number, username or email address")
	}
	acc, err := s.Store.GetAccount(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return s.Backend.FindPerson(r.Context(), acc.ID, in.Identifier)
}

func (s *Server) startChat(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		PersonID string `json:"person_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.PersonID == "" {
		return nil, badRequest("person_id is missing")
	}
	acc, err := s.Store.GetAccount(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return s.Backend.StartChat(r.Context(), acc.ID, in.PersonID)
}

// searchPeople finds people by name beyond the address book, where the network can.
func (s *Server) searchPeople(_ http.ResponseWriter, r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) < 2 || len(q) > 200 {
		return nil, badRequest("Type at least two letters of a name")
	}
	acc, err := s.Store.GetAccount(r.Context(), r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return s.Backend.SearchPeople(r.Context(), acc.ID, q)
}
