package logging_test

import (
	"bytes"
	"testing"

	"charm.land/log/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/DaanV2/go-document-it/infrastructure/logging"
)

func TestSetupWriter(t *testing.T) {
	tests := []struct {
		name    string
		opts    logging.Options
		wantErr bool
	}{
		{name: "defaults", opts: logging.Options{Level: "info"}},
		{name: "json", opts: logging.Options{Level: "debug", Format: "json"}},
		{name: "logfmt", opts: logging.Options{Level: "warn", Format: "logfmt"}},
		{name: "bad level", opts: logging.Options{Level: "loud"}, wantErr: true},
		{name: "bad format", opts: logging.Options{Level: "info", Format: "xml"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			err := logging.SetupWriter(&buf, tt.opts)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSetupWriterJSONOutput(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, logging.SetupWriter(&buf, logging.Options{Level: "info", Format: "json"}))

	log.Info("hello", "key", "value")

	assert.Contains(t, buf.String(), `"msg":"hello"`)
}
