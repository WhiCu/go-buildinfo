package buildinfo

import "runtime/debug"

var (
	ServiceName = "slotify"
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
	info := Info{
		ServiceName: ServiceName,
		Version:     Version,
		Commit:      Commit,
		BuildDate:   BuildDate,
	}

	if bi, ok := debug.ReadBuildInfo(); ok {
		info.GoVersion = bi.GoVersion

		for _, s := range bi.Settings {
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
