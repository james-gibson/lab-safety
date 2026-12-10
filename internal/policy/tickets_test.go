package policy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestParseTicketsActivity(t *testing.T) {
	data, err := os.ReadFile("testdata/tickets-activity.json")
	if err != nil {
		t.Fatal(err)
	}
	tickets, err := ParseTickets(data)
	if err != nil {
		t.Fatalf("ParseTickets: %v", err)
	}
	if len(tickets) != 2 {
		t.Fatalf("tickets = %d", len(tickets))
	}
	if tickets[0].Repo != "james-gibson/isotope" || tickets[0].Number != 46 {
		t.Fatalf("first = %+v", tickets[0])
	}
	if tickets[0].State != "open" || !strings.Contains(tickets[0].Body, "6fBc") {
		t.Fatalf("first body/state = %+v", tickets[0])
	}
}

func TestParseTicketsQdrant(t *testing.T) {
	data, err := os.ReadFile("testdata/tickets-qdrant.json")
	if err != nil {
		t.Fatal(err)
	}
	tickets, err := ParseTickets(data)
	if err != nil {
		t.Fatalf("ParseTickets: %v", err)
	}
	if len(tickets) != 2 {
		t.Fatalf("tickets = %d", len(tickets))
	}
	if tickets[0].Repo != "james-gibson/isotope" || tickets[0].Title == "" {
		t.Fatalf("first = %+v", tickets[0])
	}
}

func TestParseTicketsJSONLAndArray(t *testing.T) {
	lines := []byte(`{"repo":"a/b","number":1,"title":"one"}` + "\n" + `{"repo":"a/b","number":2,"title":"two"}` + "\n")
	tickets, err := ParseTickets(lines)
	if err != nil {
		t.Fatalf("JSONL: %v", err)
	}
	if len(tickets) != 2 || tickets[1].Number != 2 {
		t.Fatalf("JSONL tickets = %+v", tickets)
	}

	array := []byte(`[{"repo":"a/b","number":3,"title":"three"}]`)
	tickets, err = ParseTickets(array)
	if err != nil {
		t.Fatalf("array: %v", err)
	}
	if len(tickets) != 1 || tickets[0].Number != 3 {
		t.Fatalf("array tickets = %+v", tickets)
	}
}

func TestIsotopesInTickets(t *testing.T) {
	tickets := []Ticket{
		{
			Repo:   "james-gibson/isotope",
			Number: 46,
			Title:  "Proposal: the desk-claim isotope",
			URL:    "https://github.com/james-gibson/isotope/issues/46",
			State:  "open",
			Body: "A desk-claim isotope:\n\nisotope\n6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24\n" +
				"web+isotope:5nhjeum3xz39rkh805OeB8TQheaM3mYEFowUE-3c9Jo\n" +
				"iso-run-verify-v1:d75a681f31e049bb\n" +
				"isotope\n6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24",
		},
		{
			Repo:   "james-gibson/lezz.go",
			Number: 96,
			Body:   strings.Repeat("a", 43), // a bare 43-char token with no "isotope" near it
		},
	}
	rows := IsotopesInTickets(tickets)
	if len(rows) != 3 {
		t.Fatalf("rows = %d: %+v", len(rows), rows)
	}
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.Isotope] = true
	}
	for _, want := range []string{
		"6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24",
		"5nhjeum3xz39rkh805OeB8TQheaM3mYEFowUE-3c9Jo",
		"iso-run-verify-v1:d75a681f31e049bb",
	} {
		if !seen[want] {
			t.Errorf("missing %q in %+v", want, rows)
		}
	}
	if groups := GroupIsotopes(rows); len(groups) != 3 {
		t.Fatalf("groups = %d", len(groups))
	}
}

func TestLoadQdrantTicketsPaginates(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/collections/kb-cocoindex/points/scroll" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("api-key"); got != "secret" {
			t.Errorf("api-key = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		if calls == 1 {
			if _, ok := body["offset"]; ok {
				t.Error("first page carried an offset")
			}
			_, _ = w.Write([]byte(`{"result":{"points":[{"payload":{"repo":"issues","github_repo":"a/b","issue_number":1,"issue_url":"https://github.com/a/b/issues/1","document":"one"}}],"next_page_offset":"page-2"}}`))
			return
		}
		if body["offset"] != "page-2" {
			t.Errorf("offset = %v", body["offset"])
		}
		_, _ = w.Write([]byte(`{"result":{"points":[{"payload":{"repo":"issues","github_repo":"a/b","issue_number":2,"issue_url":"https://github.com/a/b/issues/2","document":"two"}}],"next_page_offset":null}}`))
	}))
	defer srv.Close()

	tickets, err := LoadQdrantTickets(context.Background(), srv.Client(), srv.URL, "kb-cocoindex", "secret", 10)
	if err != nil {
		t.Fatalf("LoadQdrantTickets: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	if len(tickets) != 2 || tickets[1].Number != 2 {
		t.Fatalf("tickets = %+v", tickets)
	}
}

func TestLoadQdrantTicketsRefusesUnsafeInput(t *testing.T) {
	if _, err := LoadQdrantTickets(context.Background(), nil, "https://example.invalid", "kb-cocoindex", "", 0); err == nil {
		t.Fatal("expected an empty-key error")
	}
	if _, err := LoadQdrantTickets(context.Background(), nil, "http://example.invalid", "kb-cocoindex", "secret", 0); err == nil {
		t.Fatal("expected a non-loopback http error")
	}
}

func TestMergeTicketsUnionsChunks(t *testing.T) {
	got := MergeTickets([]Ticket{
		{Repo: "a/b", Number: 1, Title: "one", Body: "first chunk"},
		{Repo: "a/b", Number: 1, Body: "second chunk"},
	})
	if len(got) != 1 {
		t.Fatalf("tickets = %d", len(got))
	}
	if !strings.Contains(got[0].Body, "first chunk") || !strings.Contains(got[0].Body, "second chunk") {
		t.Fatalf("body = %q", got[0].Body)
	}
}

func TestCheckListsTicketIsotopes(t *testing.T) {
	findings, err := Check(Options{
		Policy: &Policy{},
		Tickets: []Ticket{{
			Repo:   "james-gibson/isotope",
			Number: 46,
			Title:  "Proposal: the desk-claim isotope",
			URL:    "https://github.com/james-gibson/isotope/issues/46",
			Body:   "isotope\n6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24",
		}},
	})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	for _, f := range findings {
		if f.Code == "ISOTOPE-IN-TICKET" {
			if f.Subject != "6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24" {
				t.Fatalf("subject = %q", f.Subject)
			}
			if !strings.Contains(f.Detail, "james-gibson/isotope#46") {
				t.Fatalf("detail = %q", f.Detail)
			}
			return
		}
	}
	t.Fatalf("no ISOTOPE-IN-TICKET finding: %+v", findings)
}
