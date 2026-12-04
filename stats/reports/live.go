package reports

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
	request *stats.BuildReportsRequest,
	opts ...live.WatchOption,
) *live.Stream[*stats.BuildReportsResponse] {
	return live.Watch(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.BuildReportsResponse, error) {
		return c.Build(connection, request, requestOptions...)
	}, opts...)
}

// WaitForBuild returns the first of Build's answers that until accepts, the current
// one included; see package live.
func (c *Client) WaitForBuild(
	ctx context.Context,
	request *stats.BuildReportsRequest,
	until func(*stats.BuildReportsResponse) bool,
	opts ...live.WaitForOption,
) (*stats.BuildReportsResponse, error) {
	return live.WaitFor(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.BuildReportsResponse, error) {
		return c.Build(connection, request, requestOptions...)
	}, until, opts...)
}

// WatchPlatformTrends streams PlatformTrends's answer now and each time it changes, until the stream
// ends; see package live.
func (c *Client) WatchPlatformTrends(
	ctx context.Context,
	request *stats.PlatformTrendsReportsRequest,
	opts ...live.WatchOption,
) *live.Stream[*stats.PlatformTrendsReportsResponse] {
	return live.Watch(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.PlatformTrendsReportsResponse, error) {
		return c.PlatformTrends(connection, request, requestOptions...)
	}, opts...)
}

// WaitForPlatformTrends returns the first of PlatformTrends's answers that until accepts, the current
// one included; see package live.
func (c *Client) WaitForPlatformTrends(
	ctx context.Context,
	request *stats.PlatformTrendsReportsRequest,
	until func(*stats.PlatformTrendsReportsResponse) bool,
	opts ...live.WaitForOption,
) (*stats.PlatformTrendsReportsResponse, error) {
	return live.WaitFor(ctx, c.options.HTTPClient, func(connection context.Context, requestOptions ...option.RequestOption) (*stats.PlatformTrendsReportsResponse, error) {
		return c.PlatformTrends(connection, request, requestOptions...)
	}, until, opts...)
}
