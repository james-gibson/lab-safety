// Package policy turns the lab's safety data sheets into the machine-readable
// policy object lab-safety publishes.
//
// This file adds the read-only ticket view: a cached GitHub issue corpus is
// scanned for isotope identifiers so a planning agent can see which isotopes a
// ticket already carries before it creates another. The reader is offline by
// default; the Qdrant path is opt-in and reads the same `repo: "issues"` cache
// the issue sync writes.
package policy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MaxTicketsBytes bounds one cached ticket document. The activity snapshot is
// metadata and the Qdrant scroll is bounded by the request; a larger local file
// is a fault, not a reason to read without limit.
const MaxTicketsBytes = 8 << 20

// MaxQdrantTickets bounds one Qdrant scroll so a broken pagination cannot make
// the check unbounded.
const MaxQdrantTickets = 10000

// maxTicketBody bounds the concatenated chunks of one ticket. A chunked cache
// can repeat a large body; the cap keeps a malformed index from growing the
// check without limit.
const maxTicketBody = 1 << 20

// Ticket is one cached GitHub issue. Body is the hydrated text when the cache
// carries it; the metadata snapshot leaves it empty.
type Ticket struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body,omitempty"`
	URL    string `json:"url,omitempty"`
	State  string `json:"state,omitempty"`
}

// TicketIsotope is one isotope found in one ticket. It is the row the check
// lists; the isotope is the subject, the ticket is the provenance.
type TicketIsotope struct {
	Isotope string `json:"isotope"`
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Title   string `json:"title"`
	URL     string `json:"url,omitempty"`
	State   string `json:"state,omitempty"`
}

// IsotopeGroup collects one isotope and every ticket that names it.
type IsotopeGroup struct {
	Isotope string          `json:"isotope"`
	Tickets []TicketIsotope `json:"tickets"`
}

var (
	// Atom tokens are the composed-skill atoms, e.g.
	// iso-run-verify-v1:d75a681f31e049bb.
	atomIsotopeRe = regexp.MustCompile(`\biso-[a-z0-9-]+-v1:[0-9a-f]{16}\b`)
	// A web+isotope: URL carries the canonical 43-character id.
	webIsotopeRe = regexp.MustCompile(`web\+isotope:([A-Za-z0-9_-]{43})`)
	// A bare id is only read when the word "isotope" is nearby. The 43-character
	// alphabet is broad enough that a bare token would otherwise match hashes.
	nearIsotopeRe = regexp.MustCompile(`(?i)\bisotope\b[\s\S]{0,120}?\b([A-Za-z0-9_-]{43})\b`)
)

// LoadTicketsFile reads a cached ticket document. It accepts the shapes the lab
// already writes: a Qdrant scroll response, the GitHub activity snapshot, a
// ticket array, one ticket object, or JSONL of ticket objects.
func LoadTicketsFile(path string) ([]Ticket, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the operator names the cache
	if err != nil {
		return nil, fmt.Errorf("tickets: read %s: %w", path, err)
	}
	if len(data) > MaxTicketsBytes {
		return nil, fmt.Errorf("tickets: %s exceeds %d bytes", path, MaxTicketsBytes)
	}
	tickets, err := ParseTickets(data)
	if err != nil {
		return nil, fmt.Errorf("tickets: %s: %w", path, err)
	}
	return tickets, nil
}

// ParseTickets decodes the supported cache shapes. Unknown fields are ignored so
// a newer snapshot does not break the reader.
func ParseTickets(data []byte) ([]Ticket, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return []Ticket{}, nil
	}

	if data[0] == '[' {
		var raw []Ticket
		if err := json.Unmarshal(data, &raw); err == nil {
			return normalizeTickets(raw), nil
		}
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err == nil {
		switch {
		case obj["repos"] != nil:
			return parseActivity(data)
		case obj["result"] != nil:
			return parseQdrantScroll(obj["result"])
		case obj["tickets"] != nil:
			var raw []Ticket
			if err := json.Unmarshal(obj["tickets"], &raw); err == nil {
				return normalizeTickets(raw), nil
			}
		case obj["number"] != nil || obj["repo"] != nil:
			var one Ticket
			if err := json.Unmarshal(data, &one); err == nil {
				return normalizeTickets([]Ticket{one}), nil
			}
		}
	}

	// JSONL is the natural export of a scroll or a `gh issue list --json` run.
	var out []Ticket
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var t Ticket
		if err := json.Unmarshal(line, &t); err != nil {
			return nil, fmt.Errorf("not a Qdrant scroll, GitHub activity snapshot, ticket array, or ticket JSONL: %w", err)
		}
		out = append(out, t)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("no tickets found")
	}
	return normalizeTickets(out), nil
}

type activitySnapshot struct {
	Repos map[string]struct {
		Issues []struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
			Body   string `json:"body"`
			URL    string `json:"url"`
			State  string `json:"state"`
		} `json:"issues"`
	} `json:"repos"`
}

func parseActivity(raw json.RawMessage) ([]Ticket, error) {
	var snap activitySnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("activity snapshot: %w", err)
	}
	var out []Ticket
	for repo, r := range snap.Repos {
		for _, i := range r.Issues {
			out = append(out, Ticket{
				Repo:   repo,
				Number: i.Number,
				Title:  i.Title,
				Body:   i.Body,
				URL:    i.URL,
				State:  i.State,
			})
		}
	}
	return normalizeTickets(out), nil
}

type scrollResponse struct {
	Points []struct {
		Payload map[string]any `json:"payload"`
	} `json:"points"`
	NextPageOffset json.RawMessage `json:"next_page_offset"`
}

func parseQdrantScroll(raw json.RawMessage) ([]Ticket, error) {
	var page scrollResponse
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, fmt.Errorf("qdrant scroll: %w", err)
	}
	var out []Ticket
	for _, p := range page.Points {
		out = append(out, ticketFromPayload(p.Payload))
	}
	return normalizeTickets(out), nil
}

func ticketFromPayload(p map[string]any) Ticket {
	t := Ticket{
		Repo:   firstString(p, "github_repo", "repo"),
		Number: intField(p, "issue_number", "number"),
		Title:  firstString(p, "title"),
		Body:   firstString(p, "document", "body"),
		URL:    firstString(p, "issue_url", "url"),
		State:  firstString(p, "issue_state", "state"),
	}
	if t.Repo == "issues" {
		// `repo` is the index's own label on a point; the issue's repo is
		// `github_repo`, and a bare "issues" is not an address.
		t.Repo = ""
	}
	if t.Title == "" {
		t.Title = firstLine(t.Body)
	}
	return t
}

// LoadQdrantTickets scrolls the issue cache. The API key is supplied by the
// caller from the environment; it is never placed in a URL or an error.
func LoadQdrantTickets(ctx context.Context, client *http.Client, baseURL, collection, apiKey string, limit int) ([]Ticket, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("tickets: qdrant api key is empty")
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("tickets: qdrant URL is not absolute: %w", err)
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname())) {
		return nil, errors.New("tickets: qdrant URL must be https unless it is loopback")
	}
	if strings.TrimSpace(collection) == "" {
		collection = "kb-cocoindex"
	}
	if limit <= 0 {
		limit = 1000
	}
	if limit > MaxQdrantTickets {
		limit = MaxQdrantTickets
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	endpoint := strings.TrimRight(baseURL, "/") + "/collections/" + url.PathEscape(collection) + "/points/scroll"
	var out []Ticket
	var offset json.RawMessage
	for {
		body := map[string]any{
			"limit":        limit,
			"with_payload": true,
			"with_vector":  false,
			"filter": map[string]any{
				"must": []any{map[string]any{
					"key":   "repo",
					"match": map[string]any{"value": "issues"},
				}},
			},
		}
		if len(offset) > 0 && string(offset) != "null" {
			body["offset"] = offset
		}
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("tickets: encode scroll: %w", err)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("tickets: build scroll request: %w", err)
		}
		req.Header.Set("api-key", apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("tickets: scroll: %w", err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, MaxTicketsBytes+1))
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("tickets: read scroll: %w", readErr)
		}
		if len(raw) > MaxTicketsBytes {
			return nil, fmt.Errorf("tickets: scroll response exceeds %d bytes", MaxTicketsBytes)
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return nil, fmt.Errorf("tickets: scroll returned %s: %s", resp.Status, boundedText(raw, 300))
		}
		var page struct {
			Result scrollResponse `json:"result"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			return nil, fmt.Errorf("tickets: decode scroll: %w", err)
		}
		for _, p := range page.Result.Points {
			out = append(out, ticketFromPayload(p.Payload))
		}
		if len(page.Result.NextPageOffset) == 0 || string(page.Result.NextPageOffset) == "null" || len(out) >= MaxQdrantTickets {
			break
		}
		offset = page.Result.NextPageOffset
	}
	return MergeTickets(out), nil
}

// MergeTickets deduplicates by repo#number, filling missing fields from a later
// copy. It is exported so a caller can combine a local cache with a scroll.
func MergeTickets(lists ...[]Ticket) []Ticket {
	seen := map[string]Ticket{}
	var order []string
	for _, list := range lists {
		for _, t := range list {
			t.normalize()
			key := ticketKey(t)
			if key == "" {
				continue
			}
			old, ok := seen[key]
			if !ok {
				seen[key] = t
				order = append(order, key)
				continue
			}
			if old.Title == "" {
				old.Title = t.Title
			}
			if old.Body == "" {
				old.Body = t.Body
			} else if t.Body != "" && len(old.Body) < maxTicketBody && !strings.Contains(old.Body, t.Body) {
				// The Qdrant cache stores an issue as chunks. A later chunk may
				// carry the isotope even when the first one does not, so the
				// ticket body is the union of its chunks.
				old.Body += "\n" + t.Body
			}
			if old.URL == "" {
				old.URL = t.URL
			}
			if old.State == "" {
				old.State = t.State
			}
			seen[key] = old
		}
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := seen[order[i]], seen[order[j]]
		if a.Repo != b.Repo {
			return a.Repo < b.Repo
		}
		return a.Number < b.Number
	})
	out := make([]Ticket, 0, len(order))
	for _, key := range order {
		out = append(out, seen[key])
	}
	return out
}

// The extracted id is the address of a procedure, not the procedure itself.
//
// The intended next layer maps an isotope onto a persisted query
// (https://www.apollographql.com/docs/kotlin/advanced/persisted-queries):
//
//	GraphQL document   -> the canonical isotope procedure
//	SHA-256 hash       -> the isotope id (base64url of the same hash)
//	variables          -> slots
//	operation manifest -> the isotope store / le.stalk collection
//	hash + variables   -> isotope id + slot bindings
//	unknown hash       -> PersistedQueryNotFound: refuse, do not improvise
//
// The seed supplies the store, surface, and auth reference; presumes: supplies
// the runtime and permissions envelope. A store must resolve the id to a
// pre-registered document. Do not enable the APQ fallback that accepts a full
// query when the hash is unknown: that is the cheap comment now and the
// expensive hole later. An agent that cannot resolve the id must stop.
//
// Provenance: the "Differences from automatic persisted queries" section of
// Apollo's persisted-queries page matches the operator's deployment experience
// with GraphQL in a former role about five years ago. No authorship or
// precedence is claimed; Apollo's docs are the source. The lab's claim is
// narrower: the isotope model is build-time and allowlisted, so it should not
// repeat those mistakes. APQ registers at runtime and is not a safelist; it must
// be off before safelisting. An isotope store is a manifest, not a cache; an
// unknown id is a refusal, never a prompt to accept the full query.
//
// An isotope is an address in the way a query plan is an address. The id names
// a procedure; the plan that resolves it is a projection over the isotope store,
// the seed, and the store's schema, not the id itself. A federated query plan
// changes when the supergraph changes (subgraph composition, entity keys,
// routing URL, router version); an isotope plan changes when its store, seed, or
// schema changes. The address is stable; the plan is versioned. The analogy is
// structural, not an identity: do not conflate the document hash
// (persisted-query id) with the query plan (routing).
// https://www.apollographql.com/docs/graphos/platform/graph-management/manage-subgraphs
//
// The SDS sheet is the isotope's organization-management record: owner, review,
// approvals, the canonical feature, and the check that publishes it. It maps to
// a GraphOS proposal configuration, not to the procedure itself: the sheet
// governs the change, the isotope id addresses the procedure.
// https://www.apollographql.com/docs/graphos/platform/schema-management/proposals/configure
//
// Dynamic skills (nested isotopes, pennies) are the runtime analogue of an
// operation collection: a named, owned, parameterized set of reusable
// capabilities. The collection is saved operations; the skill is the installed
// capability; the isotope id addresses the procedure.
// https://www.apollographql.com/docs/graphos/platform/explorer/operation-collections
//
// Variants are environments of one graph; growth needs planning. Isotopes skip
// that by agreeing to stay out of each other's way: each is an independent
// address with its own slots, and composition is a selection (a le.stalk
// collection), not a schema migration. The agreement is the atom discipline:
// one atom per distinct behaviour, no synonyms.
// https://www.apollographql.com/docs/graphos/platform/graph-management/variants
//
// The chain reaches product/feature planning and traffic cost: the collection
// and sheet decide what exists, the persisted query decides what is allowed, the
// address/plan decides how it resolves, and the allowance records what it cost.
// The accounting distinguishes the credential (pennies: per credential), the
// traffic (the plan meters), and the per-decision record (forecast.json,
// usage.limit). A planning decision has a measured cost; it is not a post-hoc
// guess. A penny is the price of one self-audited task, not a request meter; the
// penny supply is the rate limit, so the limit cannot drift from the ledger.
//
// IsotopesInTickets extracts every isotope an issue names, one row per
// isotope/ticket pair. The result is sorted for a stable check output.
func IsotopesInTickets(tickets []Ticket) []TicketIsotope {
	var out []TicketIsotope
	for _, t := range tickets {
		seen := map[string]bool{}
		for _, id := range extractIsotopes(t.Title + "\n" + t.Body) {
			if seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, TicketIsotope{
				Isotope: id,
				Repo:    t.Repo,
				Number:  t.Number,
				Title:   t.Title,
				URL:     t.URL,
				State:   t.State,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Isotope != out[j].Isotope {
			return out[i].Isotope < out[j].Isotope
		}
		if out[i].Repo != out[j].Repo {
			return out[i].Repo < out[j].Repo
		}
		return out[i].Number < out[j].Number
	})
	return out
}

// GroupIsotopes folds the flat rows into one group per isotope.
func GroupIsotopes(rows []TicketIsotope) []IsotopeGroup {
	var groups []IsotopeGroup
	index := map[string]int{}
	for _, r := range rows {
		i, ok := index[r.Isotope]
		if !ok {
			i = len(groups)
			index[r.Isotope] = i
			groups = append(groups, IsotopeGroup{Isotope: r.Isotope})
		}
		groups[i].Tickets = append(groups[i].Tickets, r)
	}
	return groups
}

func extractIsotopes(text string) []string {
	set := map[string]bool{}
	for _, m := range atomIsotopeRe.FindAllString(text, -1) {
		set[m] = true
	}
	for _, m := range webIsotopeRe.FindAllStringSubmatch(text, -1) {
		set[m[1]] = true
	}
	for _, m := range nearIsotopeRe.FindAllStringSubmatch(text, -1) {
		set[m[1]] = true
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func normalizeTickets(in []Ticket) []Ticket {
	for i := range in {
		in[i].normalize()
	}
	return MergeTickets(in)
}

func (t *Ticket) normalize() {
	t.Repo = strings.TrimSpace(t.Repo)
	t.Title = strings.TrimSpace(t.Title)
	t.Body = strings.TrimSpace(t.Body)
	t.URL = strings.TrimSpace(t.URL)
	t.State = strings.TrimSpace(t.State)
	if t.Repo == "" {
		if repo, number, ok := repoFromURL(t.URL); ok {
			t.Repo = repo
			if t.Number == 0 {
				t.Number = number
			}
		}
	}
	if t.URL == "" && t.Repo != "" && t.Number > 0 {
		t.URL = fmt.Sprintf("https://github.com/%s/issues/%d", t.Repo, t.Number)
	}
}

func ticketKey(t Ticket) string {
	if t.Repo != "" && t.Number > 0 {
		return fmt.Sprintf("%s#%d", t.Repo, t.Number)
	}
	return t.URL
}

func repoFromURL(raw string) (string, int, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", 0, false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 4 || (parts[2] != "issues" && parts[2] != "pull") {
		return "", 0, false
	}
	n, err := strconv.Atoi(parts[3])
	if err != nil {
		return "", 0, false
	}
	return parts[0] + "/" + parts[1], n, true
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func intField(m map[string]any, keys ...string) int {
	for _, k := range keys {
		switch v := m[k].(type) {
		case float64:
			return int(v)
		case int:
			return v
		case json.Number:
			n, _ := strconv.Atoi(v.String())
			return n
		case string:
			n, _ := strconv.Atoi(v)
			return n
		}
	}
	return 0
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func boundedText(data []byte, max int) string {
	s := strings.TrimSpace(string(data))
	if len(s) > max {
		return s[:max]
	}
	return s
}
