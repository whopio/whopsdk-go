package client

import (
	"net/http"

	"github.com/whopio/whopsdk-go/v2/core"
	"github.com/whopio/whopsdk-go/v2/internal"
	"github.com/whopio/whopsdk-go/v2/oidc"
	"github.com/whopio/whopsdk-go/v2/option"
)

// NewWhopWithOIDC returns a client that authenticates with your cloud provider's OIDC identity token
// instead of an API key. It exchanges the identity token for a short-lived Whop access token at the API
// the client's own options name, and renews it before it expires. The oidc package documents the
// renewal and the errors requests return when an exchange fails.
//
//	whop, err := client.NewWhopWithOIDC(
//		oidc.Options{
//			RoleID:        "aurl_xxxxxxxxxxxxx",
//			IdentityToken: oidc.GitHubActions(oidc.IdentityOptions{}),
//		},
//		option.WithEnvironment(whopsdk.Environments.Sandbox),
//	)
//
// A request's own option.WithEnvironment or option.WithBaseURL doesn't move the exchange, so give each
// environment a client of its own.
//
// The exchange and the API requests go through credentials.HTTPClient, or else the *http.Client given to
// option.WithHTTPClient. It returns an error when credentials names no role or no identity token source,
// and when option.WithHTTPClient was given another kind of client.
//
//nolint:staticcheck // Callers have this function in place of the deprecated oidc.NewHTTPClient and BaseURL.
func NewWhopWithOIDC(credentials oidc.Options, opts ...option.RequestOption) (*Whop, error) {
	options := core.NewRequestOptions(opts...)
	if credentials.BaseURL == "" {
		credentials.BaseURL = internal.ResolveBaseURL(
			options.BaseURL,
			internal.ResolveEnvironmentBaseURL(options.Environment, "API"),
		)
	}
	if credentials.HTTPClient == nil && options.HTTPClient != nil {
		httpClient, ok := options.HTTPClient.(*http.Client)
		if !ok {
			return nil, &oidc.Error{Message: "Pass option.WithHTTPClient an *http.Client to authenticate with OIDC."}
		}
		credentials.HTTPClient = httpClient
	}

	authenticated, err := oidc.NewHTTPClient(credentials)
	if err != nil {
		return nil, err
	}
	withOIDC := append([]option.RequestOption{}, opts...)
	return NewWhop(append(withOIDC, option.WithHTTPClient(authenticated))...), nil
}
