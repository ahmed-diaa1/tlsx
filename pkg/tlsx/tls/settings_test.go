package tls

import (
	"testing"

	"github.com/projectdiscovery/tlsx/pkg/tlsx/clients"
)

func TestCipherEnumSettingsDoNotMutateOptions(t *testing.T) {
	opts := &clients.Options{}
	timeout, concurrency := cipherEnumSettings(opts)
	if timeout != 5 || concurrency != 1 {
		t.Errorf("defaults = (%d, %d), want (5, 1)", timeout, concurrency)
	}
	if opts.Timeout != 0 || opts.CipherConcurrency != 0 {
		t.Errorf("shared Options were written: Timeout=%d CipherConcurrency=%d", opts.Timeout, opts.CipherConcurrency)
	}
}

func TestCipherEnumSettingsKeepConfiguredValues(t *testing.T) {
	opts := &clients.Options{Timeout: 12, CipherConcurrency: 4}
	timeout, concurrency := cipherEnumSettings(opts)
	if timeout != 12 || concurrency != 4 {
		t.Errorf("got (%d, %d), want (12, 4)", timeout, concurrency)
	}
}
