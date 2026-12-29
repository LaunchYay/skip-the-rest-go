package skiptherest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func fake(t *testing.T, status int, body string, want map[string]string) *Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range want {
			if got := r.URL.Query().Get(k); got != v {
				t.Errorf("%s: asked %q, want %q", k, got, v)
			}
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(s.Close)
	return &Client{base: s.URL}
}

func TestCost(t *testing.T) {
	c := fake(t, 200, `{"tool":"acme","name":"Acme","page":"https://skiptherest.com/tools/acme?people=7","costs":{"says":"$84 a month","a_month":84,"a_year":1008,"currency":"usd","plan":"Standard","seen_at":[{"page":"https://acme.test/pricing","words":"$12 /seat/mo","seen":"2026-12-27"}]},"with_more_or_less":[{"for":"1 person","costs":"free","plan":"Free"}]}`,
		map[string]string{"tool": "acme & co", "people": "7", "pay": "year"})
	got, err := c.Cost(context.Background(), "acme & co", 7, LeastOverAYear)
	if err != nil {
		t.Fatal(err)
	}
	if *got.Price.AMonth != 84 || got.Price.SeenAt[0].Seen != "2026-12-27" || got.Others[0].Team != "1 person" {
		t.Errorf("%+v", got)
	}
}

func TestPriceOnRequest(t *testing.T) {
	c := fake(t, 200, `{"tool":"acme","name":"Acme","costs":{"says":"on request"}}`, map[string]string{"pay": ""})
	got, err := c.Cost(context.Background(), "acme", 7, Monthly)
	if err != nil || got.Price.AMonth != nil || got.Price.Says != "on request" {
		t.Errorf("%+v %v", got, err)
	}
}

func TestUnknownTool(t *testing.T) {
	c := fake(t, 404, `{"error":"We don't have it."}`, nil)
	_, err := c.Cost(context.Background(), "nope", 1, Monthly)
	var no *Error
	if !errors.As(err, &no) || no.Status != 404 || no.Says != "We don't have it." {
		t.Errorf("%v", err)
	}
}

func TestChanges(t *testing.T) {
	c := fake(t, 200, `{"changes":[{"day":"2026-12-20","tool":"acme","says":"Standard went from $10 to $12","dearer":true}]}`, map[string]string{"since": "2026-12-01"})
	got, err := c.Changes(context.Background(), "acme", time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(got) != 1 || !*got[0].Dearer {
		t.Errorf("%+v %v", got, err)
	}
}

// Asks the real API: LIVE=1 go test ./...
func TestLive(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("needs the network")
	}
	var c Client
	kinds, err := c.Kinds(context.Background())
	if err != nil || len(kinds) == 0 || kinds[0].Tools == 0 {
		t.Fatalf("%+v %v", kinds, err)
	}
	cost, err := c.Cost(context.Background(), "calendly", 7, Monthly)
	if err != nil || cost.Price.AMonth == nil || len(cost.Price.SeenAt) == 0 {
		t.Fatalf("%+v %v", cost, err)
	}
	if _, err = c.Changes(context.Background(), "calendly", time.Now().AddDate(0, -1, 0)); err != nil {
		t.Fatal(err)
	}
}
