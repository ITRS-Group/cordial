package rest

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// two servers, a and b, which are different origins; a redirects to b
// with the given status and b records the request it gets
type redirectEnv struct {
	a, b       *httptest.Server
	gotMethod  string
	gotHeader  http.Header
	gotBody    string
	bWasCalled bool
}

func newRedirectEnv(t *testing.T, code int) *redirectEnv {
	t.Helper()
	e := &redirectEnv{}
	e.b = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		e.bWasCalled, e.gotMethod, e.gotHeader, e.gotBody = true, r.Method, r.Header.Clone(), string(b)
	}))
	e.a = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, e.b.URL, code)
	}))
	t.Cleanup(e.a.Close)
	t.Cleanup(e.b.Close)
	return e
}

func TestSameOriginRedirectsStripsHeadersWithNilBase(t *testing.T) {
	e := newRedirectEnv(t, http.StatusFound)
	c := &http.Client{}
	SameOriginRedirects(c, nil, "X-Api-Key")
	req, _ := http.NewRequest("GET", e.a.URL, nil)
	req.Header.Set("X-Api-Key", "secret")
	req.Header.Set("X-Other", "keep")
	req.Header.Set("Authorization", "Basic abc")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !e.bWasCalled || e.gotHeader.Get("X-Api-Key") != "" || e.gotHeader.Get("Authorization") != "" || e.gotHeader.Get("X-Other") != "keep" {
		t.Errorf("redirected request headers = %v", e.gotHeader)
	}
}

// the standard library forwards custom headers, which is why the
// helper exists
func TestStandardLibraryForwardsCustomHeaders(t *testing.T) {
	e := newRedirectEnv(t, http.StatusFound)
	req, _ := http.NewRequest("GET", e.a.URL, nil)
	req.Header.Set("X-Api-Key", "secret")
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if e.gotHeader.Get("X-Api-Key") != "secret" {
		t.Skip("this Go version no longer forwards custom headers")
	}
}

func TestRefuseBodyRedirects(t *testing.T) {
	for _, tc := range []struct {
		code     int
		refused  bool
		wantBody string
	}{
		{http.StatusFound, false, ""},            // becomes a GET without the body
		{http.StatusSeeOther, false, ""},         // likewise
		{http.StatusTemporaryRedirect, true, ""}, // would re-send the body
		{http.StatusPermanentRedirect, true, ""}, // likewise
	} {
		e := newRedirectEnv(t, tc.code)
		c := &http.Client{}
		RefuseBodyRedirects(c)
		req, _ := http.NewRequest("POST", e.a.URL, strings.NewReader(`{"password":"x"}`))
		resp, err := c.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		if tc.refused {
			if !errors.Is(err, ErrBodyRedirect) || e.bWasCalled {
				t.Errorf("%d: err = %v, other origin called = %v", tc.code, err, e.bWasCalled)
			}
			continue
		}
		if err != nil || !e.bWasCalled || e.gotMethod != "GET" || e.gotBody != "" {
			t.Errorf("%d: err = %v, got %s %q", tc.code, err, e.gotMethod, e.gotBody)
		}
	}
}

func TestRefuseBodyRedirectsSameOriginAllowed(t *testing.T) {
	var gotBody string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/next", http.StatusTemporaryRedirect)
			return
		}
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
	}))
	defer srv.Close()
	c := &http.Client{}
	RefuseBodyRedirects(c)
	resp, err := c.Post(srv.URL, "application/json", strings.NewReader("body"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotBody != "body" {
		t.Errorf("body = %q", gotBody)
	}
}
