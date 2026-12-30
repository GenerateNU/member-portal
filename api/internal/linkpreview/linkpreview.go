package linkpreview

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const (
	maxPageBytes   = 4 << 20
	maxTextLength  = 300
	requestTimeout = 8 * time.Second
)

var errAddressNotPublic = errors.New("address is not public")

type LinkPreview struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
}

type Client struct{ http *http.Client }

func NewClient() *Client { return newClient(requirePublicWebAddress) }

func newClient(checkAddress func(netip.AddrPort) error) *Client {
	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
		// Runs on the resolved address of every connection, so redirects and DNS answers can't reach internal hosts.
		Control: func(_, address string, _ syscall.RawConn) error {
			addrPort, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			return checkAddress(addrPort)
		},
	}
	return &Client{http: &http.Client{
		Timeout:   requestTimeout,
		Transport: &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, DisableKeepAlives: true},
	}}
}

var nonPublicPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("fec0::/10"),
}

func requirePublicWebAddress(addrPort netip.AddrPort) error {
	address := addrPort.Addr().Unmap()
	if port := addrPort.Port(); port != 80 && port != 443 {
		return errAddressNotPublic
	}
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return errAddressNotPublic
	}
	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(address) {
			return errAddressNotPublic
		}
	}
	return nil
}

func (c *Client) Fetch(ctx context.Context, pageURL string) (LinkPreview, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return LinkPreview{}, err
	}
	req.Header.Set("User-Agent", "LinkPreview/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	res, err := c.http.Do(req)
	if err != nil {
		return LinkPreview{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return LinkPreview{}, fmt.Errorf("page answered %d", res.StatusCode)
	}
	contentType := res.Header.Get("Content-Type")
	if mediaType, _, _ := mime.ParseMediaType(contentType); mediaType != "text/html" && mediaType != "application/xhtml+xml" {
		return LinkPreview{}, fmt.Errorf("page is %q, not HTML", contentType)
	}
	page, err := charset.NewReader(io.LimitReader(res.Body, maxPageBytes), contentType)
	if err != nil {
		return LinkPreview{}, err
	}
	return readPreview(page, res.Request.URL)
}

func readPreview(page io.Reader, pageURL *url.URL) (LinkPreview, error) {
	var titleTag, amazonImage string
	metaContent := map[string]string{}
	tokens := html.NewTokenizer(page)
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			if err := tokens.Err(); err != io.EOF {
				return LinkPreview{}, err
			}
			title := shorten(firstNonEmpty(metaContent["og:title"], metaContent["twitter:title"], titleTag))
			if strings.EqualFold(title, strings.TrimPrefix(pageURL.Hostname(), "www.")) {
				title = ""
			}
			return LinkPreview{
				Title:       title,
				Description: shorten(firstNonEmpty(metaContent["og:description"], metaContent["description"])),
				ImageURL:    secureImageURL(pageURL, firstNonEmpty(metaContent["og:image"], metaContent["twitter:image"], amazonImage)),
			}, nil
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokens.Token()
			switch token.Data {
			case "title":
				if titleTag == "" && tokens.Next() == html.TextToken {
					titleTag = tokens.Token().Data
				}
			case "meta":
				name := strings.ToLower(firstNonEmpty(attribute(token, "property"), attribute(token, "name")))
				if metaContent[name] == "" {
					metaContent[name] = attribute(token, "content")
				}
			case "img":
				if attribute(token, "id") == "landingImage" {
					amazonImage = firstNonEmpty(attribute(token, "data-old-hires"), attribute(token, "src"))
				}
			}
		}
	}
}

func attribute(token html.Token, name string) string {
	for _, a := range token.Attr {
		if a.Key == name {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func shorten(text string) string {
	// Some stores escape their metadata twice.
	text = strings.Join(strings.Fields(html.UnescapeString(text)), " ")
	if characters := []rune(text); len(characters) > maxTextLength {
		return strings.TrimSpace(string(characters[:maxTextLength-1])) + "…"
	}
	return text
}

func secureImageURL(pageURL *url.URL, imageURL string) string {
	if imageURL == "" {
		return ""
	}
	resolved, err := pageURL.Parse(imageURL)
	if err != nil || (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host == "" {
		return ""
	}
	resolved.Scheme = "https"
	return resolved.String()
}
