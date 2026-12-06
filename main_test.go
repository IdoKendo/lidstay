package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBatteryCutoff(t *testing.T) {
	for _, tc := range []struct {
		name, initial, during, writes, message string
	}{
		{"low at startup", "20", "20", "", "battery is already"},
		{"threshold crossed", "21", "20", "1\n0\n", ""},
		{"invalid reading during session", "90", "101", "1\n0\n", "could not read internal battery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("STATE", dir)
			t.Setenv("INITIAL", tc.initial)
			t.Setenv("DURING", tc.during)
			p := power{filepath.Join(dir, "pmset"), filepath.Join(dir, "sudo")}
			for path, script := range map[string]string{
				p.sudo: `test "$1" = "-n" || exit 2
shift
exec "$@"`,
				p.pmset: `case "$*" in
  "-g") echo "Currently in use:"; test ! -f "$STATE/flag" || echo " SleepDisabled $(cat "$STATE/flag")" ;;
  "-g batt") n=$INITIAL; test ! -f "$STATE/flag" || n=$DURING
    echo "Now drawing from 'Battery Power'"; echo " -InternalBattery-0 (id=1) $n%; discharging" ;;
  "-a disablesleep "[01]) echo "$3" > "$STATE/flag"; echo "$3" >> "$STATE/writes" ;;
  *) exit 2 ;;
esac`,
			} {
				if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0700); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := p.stay(ctx, 0)
			if ctx.Err() != nil || (tc.message == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.message)) {
				t.Fatalf("session returned %v (context: %v), want %q", err, ctx.Err(), tc.message)
			}
			writes, err := os.ReadFile(filepath.Join(dir, "writes"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if string(writes) != tc.writes {
				t.Errorf("sleep setting writes = %q, want %q", writes, tc.writes)
			}
		})
	}
}
