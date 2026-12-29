// Package skiptherest tells what online software costs for a team of a given
// size, with the maker's own page behind each price.
//
// It asks the free API of [Skip The Rest], a software directory that reads the
// prices makers publish. No key and no account. The [API] takes 120 requests a
// minute, and this package doesn't retry by itself.
//
// Prices change. [Source.Seen] is the day on which a price was last seen on its
// maker's page: pass it on together with the price.
//
// [Skip The Rest]: https://skiptherest.com
// [API]: https://skiptherest.com/api
package skiptherest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	version = "0.1.0"
	api     = "https://skiptherest.com/api"
)

// Client asks the API. The zero value is ready to use.
type Client struct {
	// HTTP does the requests. Nil means a client that waits at most 30 seconds.
	HTTP *http.Client

	base string // for the tests
}

// Pay is how the team wants to pay.
type Pay string

const (
	// Monthly is the price by the month, with what a year at once would save beside it.
	Monthly Pay = ""
	// LeastOverAYear is whatever costs least over a year, a year at once included.
	LeastOverAYear Pay = "year"
	// AnyMonth is only what can be stopped any month.
	AnyMonth Pay = "month"
)

// Cost is what a tool costs for one team.
type Cost struct {
	// Tool is its name in the API, Name the one that people know.
	Tool string `json:"tool"`
	Name string `json:"name"`
	// Page is the page about it, for the same number of people.
	Page  string `json:"page"`
	Price Price  `json:"costs"`
	// Others has the price for smaller and larger teams.
	Others []Step `json:"with_more_or_less"`
}

// Price is the price for one team.
type Price struct {
	// Says is the price in words. Also "free", "on request" or "not known".
	Says string `json:"says"`
	// AMonth and AYear are nil when the maker names no price.
	AMonth *float64 `json:"a_month"`
	AYear  *float64 `json:"a_year"`
	// Once is the amount of something that is paid once.
	Once *float64 `json:"once"`
	// Currency is the one the maker asks for, such as "usd". Nothing is converted.
	Currency string `json:"currency"`
	// Plan is the plan that a team of this size needs, How says how the sum is made.
	Plan string `json:"plan"`
	How  string `json:"how"`
	// SeenAt has the maker's pages behind the price.
	SeenAt []Source `json:"seen_at"`
}

// Source is a page of the maker that shows a price.
type Source struct {
	Page  string `json:"page"`
	Words string `json:"words"`
	// Seen is the day on which the words were last seen there, as 2006-01-02.
	Seen string `json:"seen"`
}

// Step is the price for a smaller or larger team, in words.
type Step struct {
	Team  string `json:"for"`
	Costs string `json:"costs"`
	Plan  string `json:"plan"`
}

// Change is something that changed at a tool: a price, a plan, a limit, or the
// tool stopped.
type Change struct {
	Day  string `json:"day"`
	Tool string `json:"tool"`
	Name string `json:"name"`
	What string `json:"what"`
	Says string `json:"says"`
	Was  string `json:"was"`
	Now  string `json:"now"`
	// Dearer is nil when the change says nothing about the price.
	Dearer *bool `json:"dearer"`
}

// Kind is a kind of software that the API covers.
type Kind struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Tools int    `json:"tools"`
	Page  string `json:"page"`
}

// Error is a no from the API in its own words, such as a tool that it doesn't have.
type Error struct {
	Status int
	Says   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("skiptherest.com answered %d: %s", e.Status, e.Says)
}

// Cost tells what tool costs for so many people. The tool goes by its name or by
// the address of its site.
func (c *Client) Cost(ctx context.Context, tool string, people int, pay Pay) (*Cost, error) {
	q := url.Values{"tool": {tool}, "people": {strconv.Itoa(people)}}
	if pay != Monthly {
		q.Set("pay", string(pay))
	}
	var answer Cost
	if err := c.ask(ctx, "cost", q, &answer); err != nil {
		return nil, err
	}
	return &answer, nil
}

// Changes tells what changed at one tool since a day.
func (c *Client) Changes(ctx context.Context, tool string, since time.Time) ([]Change, error) {
	var answer struct{ Changes []Change }
	err := c.ask(ctx, "changed", url.Values{"tool": {tool}, "since": {since.Format("2006-01-02")}}, &answer)
	return answer.Changes, err
}

// Kinds lists the kinds of software that the API covers.
func (c *Client) Kinds(ctx context.Context) ([]Kind, error) {
	var answer struct{ Kinds []Kind }
	err := c.ask(ctx, "kinds", nil, &answer)
	return answer.Kinds, err
}

func (c *Client) ask(ctx context.Context, path string, q url.Values, answer any) error {
	base, client := c.base, c.HTTP
	if base == "" {
		base = api
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "skip-the-rest-go/"+version)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		var no struct{ Error string }
		if json.Unmarshal(body, &no) != nil || no.Error == "" {
			no.Error = strings.TrimSpace(string(body[:min(len(body), 200)]))
		}
		return &Error{Status: res.StatusCode, Says: no.Error}
	}
	return json.Unmarshal(body, answer)
}
