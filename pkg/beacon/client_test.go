package beacon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetValidator(t *testing.T) {
	tests := []struct {
		name    string
		code    int
		body    string
		want    string
		wantErr string
	}{
		{name: "found", code: 200, body: `{"data":{"status":"active_online"}}`, want: "active_online"},
		{name: "unknown key", code: 400, body: `pubkey(s) did not resolve to a validator`, wantErr: "not found"},
		{name: "server error", code: 500, wantErr: "response was 500"},
		{name: "bad body", code: 200, body: `nonsense`, wantErr: "invalid character"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v1/validator/0xabc" {
					t.Errorf("path = %q", r.URL.Path)
				}
				w.WriteHeader(tt.code)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer s.Close()

			got, err := NewClient(s.Client(), s.URL, 100, time.Second).GetValidator(context.Background(), "0xabc")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("GetValidator() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got.Data.Status != tt.want {
				t.Fatalf("GetValidator() = %+v, %v; want status %q", got, err, tt.want)
			}
		})
	}
}
