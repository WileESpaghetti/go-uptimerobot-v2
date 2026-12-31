package cmd

import (
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func TestTimeFlag(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    int64
		wantErr bool
	}{
		{"omitted", nil, 0, false},
		{"Unix seconds", []string{"--date=1729987200"}, 1729987200, false},
		{"date before layout", []string{"--date=2024-10-27", "--date-format=2006-01-02"}, 1729987200, false},
		{"layout before date", []string{"--date-format=" + time.RFC3339, "--date=2024-10-27T02:00:00+02:00"}, 1729987200, false},
		{"missing layout", []string{"--date=2024-10-27"}, 0, true},
		{"missing date", []string{"--date-format=2006-01-02"}, 0, true},
		{"invalid date", []string{"--date=2024-02-30", "--date-format=2006-01-02"}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{}
			addTimeFlag(cmd, "date", "Test date")
			if err := cmd.ParseFlags(tt.args); err != nil {
				t.Fatal(err)
			}
			got, err := readTimeFlag(cmd, "date")
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("got (%d, %v), want (%d, error=%t)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
