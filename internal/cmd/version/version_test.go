package version

import (
	"bytes"
	"testing"
)

func TestVersion(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{
			name:    "default",
			args:    []string{},
			want:    "minigit v0.1.0\n",
			wantErr: false,
		},
		{
			name: "short shorthand",
			args: []string{"-s"},
			want: "v0.1.0\n",
		},
		{
			name: "short longhand",
			args: []string{"--short"},
			want: "v0.1.0\n",
		},
		{
			name:    "invalid flag",
			args:    []string{"--invalid"},
			wantErr: true,
		},
		{
			name: "explicit true",
			args: []string{"--short=true"},
			want: "v0.1.0\n",
		},
		{
			name: "explicit false",
			args: []string{"--short=false"},
			want: "minigit v0.1.0\n",
		},
		{
			name:    "unexpected argument",
			args:    []string{"hello"},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := New()

			var output bytes.Buffer

			cmd.SetOut(&output)
			cmd.SetArgs(tc.args)

			err := cmd.Execute()

			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			got := output.String()

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
