package googledrive

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func clientFor(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("supportsAllDrives") != "true" {
			t.Errorf("%s %s without supportsAllDrives", r.Method, r.URL)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL, "parent", server.Client())
}

func TestCreateFolderSharesItWithAnyoneWithTheLink(t *testing.T) {
	var permission struct{ Role, Type string }
	client := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/drive/v3/files":
			var folder struct{ Parents []string }
			if err := json.NewDecoder(r.Body).Decode(&folder); err != nil || !slices.Equal(folder.Parents, []string{"parent"}) {
				t.Errorf("folder = %+v, %v, want it in parent", folder, err)
			}
			w.Write([]byte(`{"id":"folder"}`))
		case "/drive/v3/files/folder/permissions":
			if err := json.NewDecoder(r.Body).Decode(&permission); err != nil {
				t.Error(err)
			}
			w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	})
	id, err := client.CreateFolder(t.Context(), "ERV-R")
	if err != nil || id != "folder" {
		t.Fatalf("CreateFolder = %q, %v", id, err)
	}
	if permission.Role != "writer" || permission.Type != "anyone" {
		t.Errorf("permission = %+v, want anyone as writer", permission)
	}
}

func TestFolderThatCannotBeSharedIsTrashed(t *testing.T) {
	trashed := false
	client := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPatch:
			trashed = r.URL.Path == "/drive/v3/files/folder"
			w.Write([]byte(`{}`))
		case r.URL.Path == "/drive/v3/files":
			w.Write([]byte(`{"id":"folder"}`))
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	})
	if _, err := client.CreateFolder(t.Context(), "ERV-R"); err == nil || !trashed {
		t.Errorf("err = %v, trashed = %v, want an error and the folder trashed", err, trashed)
	}
}

func TestUploadFileSendsMetadataThenContent(t *testing.T) {
	client := clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/related" || r.URL.Query().Get("uploadType") != "multipart" {
			t.Fatalf("Content-Type = %q, query = %q", r.Header.Get("Content-Type"), r.URL.RawQuery)
		}
		parts := multipart.NewReader(r.Body, params["boundary"])
		first, err := parts.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		var metadata struct {
			Name    string
			Parents []string
		}
		if err := json.NewDecoder(first).Decode(&metadata); err != nil {
			t.Fatal(err)
		}
		second, err := parts.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(second)
		if metadata.Name != "lunch.pdf" || !slices.Equal(metadata.Parents, []string{"folder"}) ||
			second.Header.Get("Content-Type") != "application/pdf" || string(content) != "%PDF" {
			t.Errorf("metadata = %+v, content = %q", metadata, content)
		}
		w.Write([]byte(`{"id":"file"}`))
	})
	id, err := client.UploadFile(t.Context(), "folder", "lunch.pdf", "application/pdf", []byte("%PDF"))
	if err != nil || id != "file" {
		t.Errorf("UploadFile = %q, %v", id, err)
	}
}

func TestDownloadingAMissingFile(t *testing.T) {
	client := clientFor(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	if _, err := client.DownloadFile(t.Context(), "gone"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}

func TestAuthorizedHTTPClientRejectsOtherCredentials(t *testing.T) {
	for _, credentials := range []string{"nonsense", "{}", `{"type":"external_account"}`} {
		if _, err := AuthorizedHTTPClient(credentials); err == nil {
			t.Errorf("AuthorizedHTTPClient(%q) succeeded, want an error", credentials)
		}
	}
	if _, err := AuthorizedHTTPClient(`{"type":"authorized_user","client_id":"a","client_secret":"b","refresh_token":"c"}`); err != nil {
		t.Errorf("authorized_user: %v", err)
	}
}
