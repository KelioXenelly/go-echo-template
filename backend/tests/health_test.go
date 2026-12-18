package tests

import (
	"encoding/json"
	"testing"
)

func TestHealth_Ping(t *testing.T) {
	resp := reqObj(t, "GET", "/ping", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var res map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&res)

	if res["success"] != true {
		t.Errorf("expected success to be true, got %v", res["success"])
	}
}

func TestHealth_RootAndAPIV1(t *testing.T) {
	for _, path := range []string{"/health", "/api/v1/health"} {
		resp := reqObj(t, "GET", path, "", nil)
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s: expected status 200, got %d", path, resp.StatusCode)
		}

		var res map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&res)

		if res["success"] != true {
			t.Errorf("GET %s: expected success to be true, got %v", path, res["success"])
		}

		data := res["data"].(map[string]interface{})
		if data["status"] != "ok" {
			t.Errorf("GET %s: expected DB status ok, got %v", path, data["status"])
		}
	}

	resp := reqObj(t, "GET", "/api/v1", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/v1: expected status 200, got %d", resp.StatusCode)
	}
}
