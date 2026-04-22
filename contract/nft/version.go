package nft

type Version interface {
	// Version returns the version of the nftables client.
	Version() string
	// Opts returns the options of the nftables client.
	Opts() map[string]string
}
