package live_test

import (
	"testing"

	client "github.com/whopio/whopsdk-go/v2/client"
	cohorts "github.com/whopio/whopsdk-go/v2/stats/cohorts"
	reports "github.com/whopio/whopsdk-go/v2/stats/reports"
	timeseries "github.com/whopio/whopsdk-go/v2/stats/timeseries"
)

// Each live read's Watch and WaitFor take exactly its read's parameters and answer its answer type:
// checkLiveRead binds its type parameters to the read's, so a method that differs does not compile.
func TestEveryLiveReadStreamsItsRead(t *testing.T) {
	t.Parallel()
	t.Run("stats.cohorts.build", func(t *testing.T) {
		t.Parallel()
		checkLiveRead(
			t,
			func(whop *client.Whop) *cohorts.Client { return whop.Stats.Cohorts },
			(*cohorts.Client).Build,
			(*cohorts.Client).WatchBuild,
			(*cohorts.Client).WaitForBuild,
		)
	})
	t.Run("stats.reports.build", func(t *testing.T) {
		t.Parallel()
		checkLiveRead(
			t,
			func(whop *client.Whop) *reports.Client { return whop.Stats.Reports },
			(*reports.Client).Build,
			(*reports.Client).WatchBuild,
			(*reports.Client).WaitForBuild,
		)
	})
	t.Run("stats.reports.platformTrends", func(t *testing.T) {
		t.Parallel()
		checkLiveRead(
			t,
			func(whop *client.Whop) *reports.Client { return whop.Stats.Reports },
			(*reports.Client).PlatformTrends,
			(*reports.Client).WatchPlatformTrends,
			(*reports.Client).WaitForPlatformTrends,
		)
	})
	t.Run("stats.timeSeries.build", func(t *testing.T) {
		t.Parallel()
		checkLiveRead(
			t,
			func(whop *client.Whop) *timeseries.Client { return whop.Stats.TimeSeries },
			(*timeseries.Client).Build,
			(*timeseries.Client).WatchBuild,
			(*timeseries.Client).WaitForBuild,
		)
	})
	t.Run("stats.timeSeries.retrieve", func(t *testing.T) {
		t.Parallel()
		checkLiveRead(
			t,
			func(whop *client.Whop) *timeseries.Client { return whop.Stats.TimeSeries },
			(*timeseries.Client).Retrieve,
			(*timeseries.Client).Watch,
			(*timeseries.Client).WaitFor,
		)
	})
}
