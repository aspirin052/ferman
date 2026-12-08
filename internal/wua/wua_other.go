//go:build !windows

package wua

// Probe is only implemented on Windows.
func Probe(Options) (*Report, error) {
	return nil, ErrUnsupported
}
