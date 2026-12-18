package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoAndPost(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1928" || health["porta"] != float64(19280) {
		t.Fatalf("health = %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Result
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if len(demo.Items) == 0 || len(demo.KPIs) != 3 {
		t.Fatalf("demo = %+v", demo)
	}

	body := strings.NewReader(`{"entries": [{"origin": "Ecuador Nacional", "cacao": 70, "aroma": 9, "acidity": 6, "bitterness": 5, "astringency": 3, "finish": 9}, {"origin": "Madagascar Sambirano", "cacao": 72, "aroma": 8, "acidity": 9, "bitterness": 4, "astringency": 2, "finish": 8}, {"origin": "Ghana Forastero", "cacao": 75, "aroma": 7, "acidity": 3, "bitterness": 7, "astringency": 5, "finish": 7}, {"origin": "Venezuela Chuao", "cacao": 68, "aroma": 10, "acidity": 5, "bitterness": 4, "astringency": 2, "finish": 10}]}`)
	resp, err = http.Post(srv.URL+Endpoint, "application/json", body)
	if err != nil {
		t.Fatal(err)
	}
	var posted Result
	_ = json.NewDecoder(resp.Body).Decode(&posted)
	resp.Body.Close()
	if resp.StatusCode != 200 || len(posted.Items) == 0 {
		t.Fatalf("posted status=%d items=%d", resp.StatusCode, len(posted.Items))
	}

	resp, err = http.Post(srv.URL+Endpoint, "application/json", strings.NewReader("{nope"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("bad json status = %d", resp.StatusCode)
	}
}
