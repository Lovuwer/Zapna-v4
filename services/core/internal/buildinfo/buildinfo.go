package buildinfo

type Info struct {
	Service       string
	Version       string
	Owner         string
	BuildSHA      string
	SchemaVersion string
}

func Default() Info {
	return Info{
		Service:       "core",
		Version:       "v1",
		Owner:         "Backend/SRE",
		BuildSHA:      "dev",
		SchemaVersion: "core.v1",
	}
}
