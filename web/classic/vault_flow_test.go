package classic_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"journal/lj"
)

func TestSignupAndPassphraseLogin(t *testing.T) {
	st, srv, ts, client := testApp(t)
	defer ts.Close()
	srv.Config.MaxUsers = 30
	page := readBody(t, get(t, client, ts.URL+"/signup"))
	if !strings.Contains(page, "friends-locked") {
		t.Fatal("missing operator notice")
	}
	res := get(t, client, ts.URL+"/signup")
	if !strings.Contains(res.Header.Get("Content-Security-Policy"), "script-src 'self'") ||
		!strings.Contains(res.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") ||
		!strings.Contains(res.Header.Get("Content-Security-Policy"), "connect-src 'self'") {
		t.Fatal(res.Header.Get("Content-Security-Policy"))
	}
	page = readBody(t, res)
	res = post(t, client, ts.URL+"/signup", url.Values{
		"csrf": {csrfToken(t, page)}, "handle": {"bob"}, "display": {"Bob"},
		"passphrase": {"hello-password"}, "confirm": {"hello-password"},
	})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatal(res.StatusCode, readBody(t, res))
	}
	res.Body.Close()
	u, err := st.UserByUsername(t.Context(), "bob")
	if err != nil || !u.HasVault || u.IsAdmin {
		t.Fatalf("%+v %v", u, err)
	}
	jar, _ := cookiejar.New(nil)
	other := &http.Client{Jar: jar, CheckRedirect: stopRedirect}
	calls := srv.Source.(*lj.Fake).LoginCalls
	loginAs(t, other, ts.URL, "bob", "hello-password")
	if srv.Source.(*lj.Fake).LoginCalls != calls {
		t.Fatal("service password was used for a profile")
	}
	jar2, _ := cookiejar.New(nil)
	bad := &http.Client{Jar: jar2, CheckRedirect: stopRedirect}
	page = readBody(t, get(t, bad, ts.URL+"/login"))
	res = post(t, bad, ts.URL+"/login", url.Values{
		"csrf": {csrfToken(t, page)}, "username": {"bob"}, "password": {"not-the-passphrase"},
	})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatal(res.StatusCode, readBody(t, res))
	}
	res.Body.Close()
	jar3, _ := cookiejar.New(nil)
	outsider := &http.Client{Jar: jar3, CheckRedirect: stopRedirect}
	page = readBody(t, get(t, outsider, ts.URL+"/signup"))
	res = post(t, outsider, ts.URL+"/signup", url.Values{
		"csrf": {csrfToken(t, page)}, "handle": {"eve"}, "display": {"Eve"},
		"passphrase": {"hello-password"}, "confirm": {"hello-password"},
	})
	if res.StatusCode != http.StatusForbidden {
		t.Fatal(res.StatusCode, readBody(t, res))
	}
	res.Body.Close()
}

func TestUnknownLoginDoesNotCallTheService(t *testing.T) {
	_, srv, ts, _ := testApp(t)
	defer ts.Close()
	calls := srv.Source.(*lj.Fake).LoginCalls
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, CheckRedirect: stopRedirect}
	page := readBody(t, get(t, client, ts.URL+"/login"))
	res := post(t, client, ts.URL+"/login", url.Values{
		"csrf": {csrfToken(t, page)}, "username": {"nobody"}, "password": {"hello-password"},
	})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatal(res.StatusCode, readBody(t, res))
	}
	res.Body.Close()
	if srv.Source.(*lj.Fake).LoginCalls != calls {
		t.Fatal("unknown handle was sent to the service")
	}
	page = readBody(t, get(t, client, ts.URL+"/login"))
	res = post(t, client, ts.URL+"/login", url.Values{
		"csrf": {csrfToken(t, page)}, "username": {"nobody"}, "password": {"hello-password"},
	})
	if res.StatusCode != http.StatusTooManyRequests || res.Header.Get("Retry-After") == "" {
		t.Fatal(res.StatusCode, res.Header.Get("Retry-After"), readBody(t, res))
	}
	res.Body.Close()
}
