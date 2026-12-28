package buildinfo

import (
	"runtime/debug"
	"testing"
)

func TestCollectFromBuildInfo(t *testing.T) {
	originalServiceName := ServiceName
	originalVersion := Version
	originalCommit := Commit
	originalBuildDate := BuildDate
	t.Cleanup(func() {
		ServiceName = originalServiceName
		Version = originalVersion
		Commit = originalCommit
		BuildDate = originalBuildDate
	})

	const (
		testServiceName   = "test-service"
		testVersion       = "1.2.3"
		testUnsetCommit   = "none"
		testBuildDate     = "2026-01-02T03:04:05Z"
		testGoVersion     = "go1.test"
		testVCSRevision   = "abc123"
		testReleaseCommit = "release-9"
	)

	ServiceName = testServiceName
	Version = testVersion
	Commit = testUnsetCommit
	BuildDate = testBuildDate

	tests := []struct {
		name      string
		commit    string
		buildInfo *debug.BuildInfo
		want      Info
	}{
		{
			name:   "without runtime build info",
			commit: testUnsetCommit,
			want: Info{
				ServiceName: testServiceName,
				Version:     testVersion,
				Commit:      testUnsetCommit,
				BuildDate:   testBuildDate,
			},
		},
		{
			name:   "uses VCS revision when commit is unset",
			commit: testUnsetCommit,
			buildInfo: &debug.BuildInfo{
				GoVersion: testGoVersion,
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: testVCSRevision},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			want: Info{
				ServiceName: testServiceName,
				Version:     testVersion,
				Commit:      testVCSRevision,
				BuildDate:   testBuildDate,
				GoVersion:   testGoVersion,
				VCSModified: true,
			},
		},
		{
			name:   "preserves configured commit",
			commit: testReleaseCommit,
			buildInfo: &debug.BuildInfo{
				GoVersion: testGoVersion,
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: testVCSRevision},
					{Key: "vcs.modified", Value: "false"},
				},
			},
			want: Info{
				ServiceName: testServiceName,
				Version:     testVersion,
				Commit:      testReleaseCommit,
				BuildDate:   testBuildDate,
				GoVersion:   testGoVersion,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Commit = tt.commit
			if got := collectFromBuildInfo(tt.buildInfo); got != tt.want {
				t.Errorf("collectFromBuildInfo() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestCollectReadsRuntimeBuildInfo(t *testing.T) {
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("debug.ReadBuildInfo() returned no build info")
	}

	got := Collect()
	if got.GoVersion != buildInfo.GoVersion {
		t.Errorf("Collect().GoVersion = %q, want %q", got.GoVersion, buildInfo.GoVersion)
	}
	if got.ServiceName != ServiceName {
		t.Errorf("Collect().ServiceName = %q, want %q", got.ServiceName, ServiceName)
	}
	if got.Version != Version {
		t.Errorf("Collect().Version = %q, want %q", got.Version, Version)
	}
	if got.BuildDate != BuildDate {
		t.Errorf("Collect().BuildDate = %q, want %q", got.BuildDate, BuildDate)
	}
}
