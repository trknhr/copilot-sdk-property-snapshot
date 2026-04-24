package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type Result struct {
	Query           string  `json:"query"`
	ResolvedAddress string  `json:"resolvedAddress"`
	Lat             float64 `json:"lat"`
	Lon             float64 `json:"lon"`
}

type feature struct {
	Geometry struct {
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties struct {
		Title string `json:"title"`
	} `json:"properties"`
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Geocode(ctx context.Context, query string) (Result, error) {
	values := url.Values{}
	values.Set("q", query)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+values.Encode(), nil)
	if err != nil {
		return Result{}, fmt.Errorf("build geocode request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("call geocode api: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("geocode api returned %s", res.Status)
	}

	var payload []feature
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return Result{}, fmt.Errorf("decode geocode response: %w", err)
	}
	if len(payload) == 0 {
		return Result{}, fmt.Errorf("no coordinates found for %q", query)
	}

	best := selectBest(query, payload)
	if len(best.Geometry.Coordinates) < 2 {
		return Result{}, fmt.Errorf("geocode response for %q did not include coordinates", query)
	}

	return Result{
		Query:           query,
		ResolvedAddress: best.Properties.Title,
		Lon:             best.Geometry.Coordinates[0],
		Lat:             best.Geometry.Coordinates[1],
	}, nil
}

func selectBest(query string, candidates []feature) feature {
	normalizedQuery := normalize(query)
	for _, candidate := range candidates {
		if strings.Contains(normalize(candidate.Properties.Title), normalizedQuery) {
			return candidate
		}
	}
	return candidates[0]
}

func normalize(value string) string {
	replacer := strings.NewReplacer(" ", "", "　", "", "-", "", "丁目", "", "番", "", "号", "")
	return replacer.Replace(strings.ToLower(strings.TrimSpace(value)))
}
