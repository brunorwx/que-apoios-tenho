package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brunorwx/que-apoios-tenho/rules/params"
)

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(newMux(params.MustDefault()))
	defer srv.Close()

	cases := []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"POST", "/v1/evaluate", `{"adults":[{"age_on_31_dec":25,"income_cat_a":"20000","prior_years_with_ab_income":0}]}`, 200, `"irs_jovem"`},
		{"POST", "/v1/evaluate", `{"adults":[]}`, 400, `"error"`},
		{"POST", "/v1/evaluate", strings.Repeat("x", maxBody+1), 413, "too large"},
		{"GET", "/v1/meta", "", 200, `"municipalities"`},
		{"GET", "/healthz", "", 200, `"ok"`},
		{"GET", "/v1/evaluate", "", 405, ""},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader(c.body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		buf := new(strings.Builder)
		_, _ = readAll(buf, resp)
		_ = resp.Body.Close()
		if resp.StatusCode != c.status || !strings.Contains(buf.String(), c.contains) {
			t.Errorf("%s %s: %d %q", c.method, c.path, resp.StatusCode, buf.String())
		}
	}
}

func readAll(dst *strings.Builder, resp *http.Response) (int64, error) {
	b := make([]byte, 32<<10)
	var n int64
	for {
		m, err := resp.Body.Read(b)
		dst.Write(b[:m])
		n += int64(m)
		if err != nil {
			return n, nil
		}
	}
}
