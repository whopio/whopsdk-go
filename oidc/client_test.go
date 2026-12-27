package oidc_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	whopsdk "github.com/whopio/whopsdk-go/v2"
	client "github.com/whopio/whopsdk-go/v2/client"
	"github.com/whopio/whopsdk-go/v2/oidc"
	option "github.com/whopio/whopsdk-go/v2/option"
)

func newWhop(t *testing.T, serverURL string) *client.Whop {
	t.Helper()
	whop, err := client.NewWhopWithOIDC(identity, option.WithBaseURL(serverURL))
	if err != nil {
		t.Fatal(err)
	}
	return whop
}

var identity = oidc.Options{
	RoleID:        "aurl_xxxxxxxxxxxxx",
	IdentityToken: func() (string, error) { return "id-token", nil },
}

type roundTrip func(*http.Request) (*http.Response, error)

func (send roundTrip) RoundTrip(request *http.Request) (*http.Response, error) { return send(request) }

func TestTheClientExchangesAtTheAPIItSendsRequestsTo(t *testing.T) {
	custom := whopsdk.Environment{API: "https://api.example.com/v1", Vault: "https://vault.example.com/v1"}
	pinned := identity
	pinned.BaseURL = "https://proxy.example.com/v1"
	for name, test := range map[string]struct {
		credentials oidc.Options
		options     []option.RequestOption
		exchange    string
		api         string
	}{
		"production by default":  {identity, nil, "https://api.whop.com/api/v1", "https://api.whop.com/api/v1"},
		"its environment":        {identity, []option.RequestOption{option.WithEnvironment(whopsdk.Environments.Sandbox)}, "https://sandbox-api.whop.com/api/v1", "https://sandbox-api.whop.com/api/v1"},
		"its own environment":    {identity, []option.RequestOption{option.WithEnvironment(custom)}, "https://api.example.com/v1", "https://api.example.com/v1"},
		"its base URL":           {identity, []option.RequestOption{option.WithEnvironment(whopsdk.Environments.Sandbox), option.WithBaseURL("https://base.example.com/v1")}, "https://base.example.com/v1", "https://base.example.com/v1"},
		"the deprecated BaseURL": {pinned, []option.RequestOption{option.WithEnvironment(whopsdk.Environments.Sandbox)}, "https://proxy.example.com/v1", "https://sandbox-api.whop.com/api/v1"},
	} {
		t.Run(name, func(t *testing.T) {
			var sent []string
			recording := &http.Client{Transport: roundTrip(func(request *http.Request) (*http.Response, error) {
				sent = append(sent, request.URL.String())
				body := io.NopCloser(strings.NewReader(`{"access_token":"whop-token-1","expires_in":3600}`))
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: body}, nil
			})}
			whop, err := client.NewWhopWithOIDC(test.credentials, append(test.options, option.WithHTTPClient(recording))...)
			if err != nil {
				t.Fatal(err)
			}

			_, err = whop.Users.Retrieve(context.Background(), &whopsdk.RetrieveUsersRequest{ID: "user_xxxxxxxxxxxxx"})

			want := []string{test.exchange + "/access_tokens/exchange", test.api + "/users/user_xxxxxxxxxxxxx"}
			if err != nil || !slices.Equal(sent, want) {
				t.Fatalf("sent = %v, want %v, err = %v", sent, want, err)
			}
		})
	}
}

func TestTheClientRefusesAnHTTPClientItCannotSendTheExchangeWith(t *testing.T) {
	httpClient, err := oidc.NewHTTPClient(identity)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.NewWhopWithOIDC(identity, option.WithHTTPClient(httpClient)); err == nil {
		t.Fatal("err = nil")
	}
}

func TestTheClientAuthenticatesWithTheExchangedToken(t *testing.T) {
	var gotAuthorization atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/access_tokens/exchange" {
			_, _ = w.Write([]byte(`{"access_token":"whop-token-1","expires_in":3600}`))
			return
		}
		gotAuthorization.Store(r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"user_xxxxxxxxxxxxx"}`))
	}))
	t.Cleanup(server.Close)

	_, err := newWhop(t, server.URL).Users.Retrieve(context.Background(), &whopsdk.RetrieveUsersRequest{ID: "user_xxxxxxxxxxxxx"})

	if err != nil || gotAuthorization.Load() != "Bearer whop-token-1" {
		t.Fatalf("Authorization = %v, err = %v", gotAuthorization.Load(), err)
	}
}

func TestTheClientReturnsTheExchangeErrorWithoutSendingTheRequest(t *testing.T) {
	var apiRequests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/access_tokens/exchange" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"type":"forbidden","message":"This network is not allowed.","code":"oidc_exchange_ip_not_allowed"}}`))
			return
		}
		atomic.AddInt32(&apiRequests, 1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	_, err := newWhop(t, server.URL).Users.Retrieve(context.Background(), &whopsdk.RetrieveUsersRequest{ID: "user_xxxxxxxxxxxxx"})

	var oidcErr *oidc.Error
	if !errors.As(err, &oidcErr) || oidcErr.Status != http.StatusForbidden || oidcErr.Code != "oidc_exchange_ip_not_allowed" {
		t.Fatalf("err = %#v", err)
	}
	if got := atomic.LoadInt32(&apiRequests); got != 0 {
		t.Fatalf("unauthenticated API requests = %d", got)
	}
}
