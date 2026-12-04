package cohorts

import (
	context "context"

	live "github.com/whopio/whopsdk-go/v2/live"
	option "github.com/whopio/whopsdk-go/v2/option"
	stats "github.com/whopio/whopsdk-go/v2/stats"
)

// WatchBuild streams Build's answer now and each time it changes, until the stream
// ends; see package live.
func (c *Client) WatchBuild(
	ctx context.Context,
	request *stats.BuildCohortsRequest,
	opts ...live.WatchOption,
) *live.Stream[*stats.BuildCohortsResponse] {
	return live.Watch(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.BuildCohortsResponse, error) {
		return c.Build(connection, request, requestOptions...)
	}, opts...)
}

// WaitForBuild returns the first of Build's answers that until accepts, the current
// one included; see package live.
func (c *Client) WaitForBuild(
	ctx context.Context,
	request *stats.BuildCohortsRequest,
	until func(*stats.BuildCohortsResponse) bool,
	opts ...live.WaitForOption,
) (*stats.BuildCohortsResponse, error) {
	return live.WaitFor(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.BuildCohortsResponse, error) {
		return c.Build(connection, request, requestOptions...)
	}, until, opts...)
}
