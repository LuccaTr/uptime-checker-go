package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	r := Check(context.Background(), srv.Client(), Target{Name: "ok", URL: srv.URL})
	if !r.Up || r.Status != 200 || r.Err != nil {
		t.Fatalf("expected up, got %+v", r)
	}
}

func TestCheckWrongStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	r := Check(context.Background(), srv.Client(), Target{Name: "down", URL: srv.URL})
	if r.Up || r.Status != 503 {
		t.Fatalf("expected down with 503, got %+v", r)
	}
}

func TestCheckCustomExpectedStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	r := Check(context.Background(), srv.Client(), Target{URL: srv.URL, ExpectedStatus: 204})
	if !r.Up {
		t.Fatalf("expected up for 204, got %+v", r)
	}
}

func TestCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()

	r := Check(context.Background(), srv.Client(), Target{URL: srv.URL, TimeoutMS: 50})
	if r.Up || r.Err == nil {
		t.Fatalf("expected timeout error, got %+v", r)
	}
}

func TestCheckAllKeepsOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()

	targets := []Target{
		{Name: "a", URL: srv.URL + "/good"},
		{Name: "b", URL: srv.URL + "/bad"},
		{Name: "c", URL: srv.URL + "/good"},
	}
	results := CheckAll(context.Background(), srv.Client(), targets, 2)
	want := []bool{true, false, true}
	for i, r := range results {
		if r.Target.Name != targets[i].Name || r.Up != want[i] {
			t.Errorf("result %d: got %s up=%v, want %s up=%v", i, r.Target.Name, r.Up, targets[i].Name, want[i])
		}
	}
}
