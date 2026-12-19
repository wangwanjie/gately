//go:build !linux && !darwin

package wireguard

func newWGClient() (wgClient, error) {
	return nil, errPlatform
}
