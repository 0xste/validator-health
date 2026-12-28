package prom

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestNewNeedsAuthAndAddress(t *testing.T) {
	tests := []struct {
		name    string
		options []func(*Client)
	}{
		{name: "no auth", options: []func(*Client){WithAddress("http://localhost")}},
		{name: "empty password", options: []func(*Client){WithAddress("http://localhost"), WithBasicAuth("u", "")}},
		{name: "no address", options: []func(*Client){WithBasicAuth("u", "p")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.options...); err == nil {
				t.Error("New() error = nil, want one")
			}
		})
	}
}

func TestGetValidatorPubkeys(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "u" || pass != "p" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"pubkey":"0xaaa"},"value":[0,"1"]},
			{"metric":{"pubkey":"0xbbb"},"value":[0,"1"]}]}}`))
	}))
	defer s.Close()

	c, err := New(WithAddress(s.URL), WithBasicAuth("u", "p"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.GetValidatorPubkeys(context.Background())
	if want := []string{"0xaaa", "0xbbb"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("GetValidatorPubkeys() = %v, %v; want %v", got, err, want)
	}
}
