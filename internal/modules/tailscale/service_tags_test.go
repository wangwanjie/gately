package tailscale

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type serviceTagTransport func(*http.Request) (*http.Response, error)

func (f serviceTagTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestServiceTagsPreserveRemote(t *testing.T) {
	client := &http.Client{Transport: serviceTagTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"name":"svc:app","tags":["tag:existing"]}`
		if r.Method == http.MethodPut {
			var d tailscaleServiceDefinition
			if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
				t.Fatal(err)
			}
			if len(d.Tags) != 2 || d.Tags[0] != "tag:existing" || d.Tags[1] != "tag:container" {
				t.Fatalf("unexpected tags: %v", d.Tags)
			}
			body = "{}"
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	api := &tailscaleServiceAPI{client: client, tailnet: "test", token: "test"}
	if err := api.upsertService(context.Background(), Service{Name: "app", Tags: []string{"tag:container", "tag:existing"}, Endpoints: []ServiceEndpoint{{Port: 443}}}); err != nil {
		t.Fatal(err)
	}
}

func TestServiceTagValidation(t *testing.T) {
	s := Service{Name: "app", Tags: []string{"tag:container", "tag:container"}, Endpoints: []ServiceEndpoint{{Proto: "tcp", Port: 22, Target: "22"}}}
	got, err := validateServices([]Service{s})
	if err != nil || len(got[0].Tags) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	s.Tags = []string{"invalid"}
	if _, err := validateServices([]Service{s}); err == nil {
		t.Fatal("expected invalid tag error")
	}
}
