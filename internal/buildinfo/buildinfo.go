package buildinfo

import "runtime/debug"

var (
	ServiceName = "buildinfo"
	Version     = "dev"
	Commit      = "none"
	BuildDate   = "unknown"
)

type Info struct {
	ServiceName string `json:"service_name"`
	Version     string `json:"version"`
	Commit      string `json:"commit"`
	BuildDate   string `json:"build_date"`
	GoVersion   string `json:"go_version"`
	VCSModified bool   `json:"vcs_modified"`
}

func Collect() Info {
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		buildInfo = nil
	}

	return collectFromBuildInfo(buildInfo)
}

func collectFromBuildInfo(buildInfo *debug.BuildInfo) Info {
	info := Info{
		ServiceName: ServiceName,
		Version:     Version,
		Commit:      Commit,
		BuildDate:   BuildDate,
	}

	if buildInfo != nil {
		info.GoVersion = buildInfo.GoVersion

		for _, s := range buildInfo.Settings {
			switch s.Key {
			case "vcs.revision":
				if info.Commit == "none" {
					info.Commit = s.Value
				}
			case "vcs.modified":
				info.VCSModified = s.Value == "true"
			}
		}
	}

	return info
}
