package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSumHoursFromSQLCValue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		in      any
		want    float64
		wantErr bool
	}{
		{"float64", float64(8.5), 8.5, false},
		{"int64", int64(4), 4, false},
		{"int", 2, 2, false},
		{"bad", "x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := sumHoursFromSQLCValue(tt.in)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}