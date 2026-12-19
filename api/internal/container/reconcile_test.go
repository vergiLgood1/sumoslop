package container

import "testing"

func TestReconcileOutcome(t *testing.T) {
	cases := []struct {
		name       string
		info       RuntimeInfo
		wantStatus string
		wantFail   string
	}{
		{
			name:       "running",
			info:       RuntimeInfo{Running: true, Status: "running"},
			wantStatus: StatusRunning,
		},
		{
			name:       "restarting",
			info:       RuntimeInfo{Running: true, Status: "restarting"},
			wantStatus: StatusRunning,
		},
		{
			name:       "created",
			info:       RuntimeInfo{Running: false, Status: "created"},
			wantStatus: StatusStopped,
		},
		{
			name:       "exited zero",
			info:       RuntimeInfo{Running: false, Status: "exited", ExitCode: 0},
			wantStatus: StatusStopped,
		},
		{
			name:       "paused",
			info:       RuntimeInfo{Running: true, Status: "paused", ExitCode: 0},
			wantStatus: StatusStopped,
		},
		{
			name:       "exit one",
			info:       RuntimeInfo{Running: false, Status: "exited", ExitCode: 1},
			wantStatus: StatusFailed,
			wantFail:   FailureContainerExited,
		},
		{
			name:       "exit 137",
			info:       RuntimeInfo{Running: false, Status: "exited", ExitCode: 137},
			wantStatus: StatusFailed,
			wantFail:   FailureContainerExited,
		},
		{
			name:       "oom killed",
			info:       RuntimeInfo{Running: false, Status: "exited", ExitCode: 0, OOMKilled: true},
			wantStatus: StatusFailed,
			wantFail:   FailureContainerExited,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, failure := reconcileOutcome(tc.info)
			if status != tc.wantStatus {
				t.Fatalf("status = %q, want %q", status, tc.wantStatus)
			}
			if tc.wantFail == "" {
				if failure != nil {
					t.Fatalf("failure = %q, want nil", *failure)
				}
				return
			}
			if failure == nil || *failure != tc.wantFail {
				t.Fatalf("failure = %v, want %q", failure, tc.wantFail)
			}
		})
	}
}
