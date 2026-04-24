package geocode

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientGeocode(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{
				"geometry": {"coordinates": [139.767125, 35.681236]},
				"properties": {"title": "東京都千代田区丸の内一丁目"}
			}
		]`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	result, err := client.Geocode(context.Background(), "東京都千代田区丸の内1-9-1")
	if err != nil {
		t.Fatalf("Geocode returned error: %v", err)
	}

	if result.Lat != 35.681236 || result.Lon != 139.767125 {
		t.Fatalf("unexpected coordinates: %+v", result)
	}
	if result.ResolvedAddress == "" {
		t.Fatal("expected resolved address to be populated")
	}
}
