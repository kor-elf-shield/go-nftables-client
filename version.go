package nft

type version struct {
	version string
	opts    map[string]string
}

func (v *version) Version() string {
	return v.version
}

func (v *version) Opts() map[string]string {
	return v.opts
}
