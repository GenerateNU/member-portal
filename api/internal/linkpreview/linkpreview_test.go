package linkpreview

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func TestReadPreview(t *testing.T) {
	pageURL, _ := url.Parse("https://shop.example/products/1")
	for name, test := range map[string]struct {
		page string
		want LinkPreview
	}{
		"Open Graph wins over the title tag": {
			`<title>Shop</title><meta property="og:title" content="Motor &amp; mount"><meta property="og:image" content="/motor.jpg"><meta name="description" content="A  motor">`,
			LinkPreview{Title: "Motor & mount", Description: "A motor", ImageURL: "https://shop.example/motor.jpg"},
		},
		"title tag only":     {`<title> Motor </title>`, LinkPreview{Title: "Motor"}},
		"insecure image":     {`<meta property="og:image" content="http://cdn.example/a.png">`, LinkPreview{ImageURL: "https://cdn.example/a.png"}},
		"unsafe image":       {`<meta property="og:image" content="javascript:alert(1)">`, LinkPreview{}},
		"Amazon image":       {`<img id="landingImage" src="https://m.example/small.jpg" data-old-hires="https://m.example/large.jpg">`, LinkPreview{ImageURL: "https://m.example/large.jpg"}},
		"escaped twice":      {`<meta property="og:title" content="Motor &amp;amp; mount">`, LinkPreview{Title: "Motor & mount"}},
		"bot check page":     {`<title>Shop.example</title>`, LinkPreview{}},
		"nothing to preview": {`<p>hello</p>`, LinkPreview{}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := readPreview(strings.NewReader(test.page), pageURL)
			if err != nil || got != test.want {
				t.Errorf("got %+v, %v, want %+v", got, err, test.want)
			}
		})
	}
}

func TestOnlyPublicWebAddressesAreAllowed(t *testing.T) {
	for address, allowed := range map[string]bool{
		"93.184.216.34:443": true, "[2606:4700::1111]:443": true, "93.184.216.34:80": true,
		"93.184.216.34:22": false, "127.0.0.1:80": false, "[::1]:80": false, "10.0.0.5:80": false,
		"192.168.1.1:443": false, "169.254.169.254:80": false, "100.64.0.1:80": false, "0.0.0.0:80": false,
		"[::ffff:127.0.0.1]:80": false, "[fd00::1]:443": false, "[fe80::1]:80": false, "[64:ff9b::7f00:1]:80": false,
	} {
		if err := requirePublicWebAddress(netip.MustParseAddrPort(address)); (err == nil) != allowed {
			t.Errorf("%s: err = %v, want allowed = %v", address, err, allowed)
		}
	}
}

func TestRedirectsToInternalAddressesAreRefused(t *testing.T) {
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("the internal server was reached")
	}))
	defer internal.Close()
	public := httptest.NewServer(http.RedirectHandler(internal.URL, http.StatusFound))
	defer public.Close()
	publicAddress := netip.MustParseAddrPort(strings.TrimPrefix(public.URL, "http://"))

	client := newClient(func(address netip.AddrPort) error {
		if address == publicAddress {
			return nil
		}
		return requirePublicWebAddress(address)
	})
	if _, err := client.Fetch(t.Context(), public.URL); !errors.Is(err, errAddressNotPublic) {
		t.Errorf("err = %v, want errAddressNotPublic", err)
	}
	if _, err := NewClient().Fetch(t.Context(), internal.URL); !errors.Is(err, errAddressNotPublic) {
		t.Errorf("err = %v, want errAddressNotPublic", err)
	}
}

func TestFetchRefusesPagesItCannotPreview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/blocked" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
	}))
	defer server.Close()
	client := newClient(func(netip.AddrPort) error { return nil })
	for _, path := range []string{"/blocked", "/file.pdf"} {
		if preview, err := client.Fetch(t.Context(), server.URL+path); err == nil {
			t.Errorf("%s: got %+v, want an error", path, preview)
		}
	}
}
