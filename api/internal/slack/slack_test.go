package slack

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDirectMessageFindsUserByEmail(t *testing.T) {
	var sentTo, sentText string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.URL.Path == "/users.lookupByEmail" {
			if r.URL.Query().Get("email") != "ada+test@generatenu.test" {
				w.Write([]byte(`{"ok":false,"error":"users_not_found"}`))
				return
			}
			w.Write([]byte(`{"ok":true,"user":{"id":"U1"}}`))
			return
		}
		var message struct{ Channel, Text string }
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			t.Error(err)
		}
		sentTo, sentText = message.Channel, message.Text
		w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	if err := client.DirectMessage(t.Context(), "ada+test@generatenu.test", "hi"); err != nil {
		t.Fatal(err)
	}
	if sentTo != "U1" || sentText != "hi" {
		t.Errorf("sent %q to %q, want hi to U1", sentText, sentTo)
	}
	if err := client.DirectMessage(t.Context(), "nobody@generatenu.test", "hi"); err == nil {
		t.Error("messaging an unknown email succeeded, want an error")
	}
}
