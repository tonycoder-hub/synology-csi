// Copyright 2021 Synology Inc.

package driver

import (
	"strings"
	"testing"
)

// iscsiadm_session uses CombinedOutput, so stderr is mixed into the text
// parseSessions reads. A warning such as "iscsiadm: could not read session
// targetname: 5" has four or more fields but no ':' in the fourth, and
// indexing that split panicked NodeUnstage (#161).
func TestParseSessionsSkipsWarningsMixedIntoSessionOutput(t *testing.T) {
	input := strings.Join([]string{
		"iscsiadm: could not read session targetname: 5",
		sessionLine(testIqn),
		"iscsiadm: could not read session targetname: 8",
	}, "\n")

	sessions := parseSessions(input)

	if len(sessions) != 1 {
		t.Fatalf("warnings should be skipped, got %d sessions: %+v", len(sessions), sessions)
	}
	got := sessions[0]
	if got.Protocol != "tcp" || got.Id != 1 || got.Portal != testPortal || got.Iqn != testIqn || got.Name != "test.target" {
		t.Errorf("parsed %+v, want protocol tcp id 1 portal %s iqn %s name test.target",
			got, testPortal, testIqn)
	}
}
