package main

import (
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0xste/validator-stats/internal/validator"
	"github.com/0xste/validator-stats/pkg/beacon"
	"github.com/spf13/viper"
)

func TestWriteValidators(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := `{"data":{"pubkey":"0xaaa","status":"slashed","slashed":true,"validatorindex":7,"exitepoch":200000}}`
		switch {
		case strings.HasSuffix(r.URL.Path, "/stats/7"):
			body = `{"data":[{"day_end":"2026-01-01T00:00:00Z"}]}`
		case strings.HasSuffix(r.URL.Path, "/0xmissing"):
			w.WriteHeader(http.StatusInternalServerError)
		}
		_, _ = w.Write([]byte(body))
	}))
	defer s.Close()

	dir := t.TempDir()
	out, info := filepath.Join(dir, "out.csv"), filepath.Join(dir, "info.csv")
	viper.Set(configOutFile, out)
	viper.Set(configInfoFile, info)
	t.Cleanup(viper.Reset)

	client := validator.NewClient(beacon.NewClient(s.Client(), s.URL, 100, time.Second), nil)
	if err := writeValidators(client, []string{"0xmissing", "0xaaa"}); err != nil {
		t.Fatal(err)
	}

	// column 1 of each row after the header: issue_type in out.csv, status in info.csv
	for file, want := range map[string]string{out: "status_slashed,slashed", info: "slashed"} {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := csv.NewReader(f).ReadAll()
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range rows[1:] {
			got = append(got, row[1])
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s column 1 = %v, want %q", filepath.Base(file), got, want)
		}
	}
}
