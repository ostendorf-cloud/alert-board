// SPDX-License-Identifier: Elastic-2.0

package alert

import (
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

func TestReopenAtSameTime(t *testing.T) {
	t.Parallel()
	now := time.Now()
	r := Recorder{Now: now}
	for _, ending := range []string{EndingResolved, EndingManual} {
		t.Run(ending, func(t *testing.T) {
			episode := sqlcgen.AlertEpisode{Ending: &ending, EndedAt: &now, EndReceivedAt: &now, ReportedStart: now}
			for _, arrival := range []bool{false, true} {
				report := Report{Started: now, Firing: true, ArrivalOrder: arrival}
				if r.reopens(report, sqlcgen.Alert{}, episode) != arrival {
					t.Errorf("unexpected reopen for arrival order %v", arrival)
				}
			}
		})
	}
}
