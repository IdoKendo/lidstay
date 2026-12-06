package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type power struct{ pmset, sudo string }

func (p power) read(args ...string) (string, error) {
	cmd := exec.Command(p.pmset, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return "", fmt.Errorf("pmset %q: %s", args, exit.Stderr)
	}
	return string(out), err
}

func (p power) disabled() (bool, error) {
	text, err := p.read("-g")
	if err != nil {
		return false, err
	}
	if !strings.Contains(text, "Currently in use:") {
		return false, errors.New("unrecognized pmset settings")
	}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || f[0] != "SleepDisabled" {
			continue
		}
		if len(f) < 2 || (f[1] != "0" && f[1] != "1") {
			return false, errors.New("invalid SleepDisabled flag")
		}
		return f[1] == "1", nil
	}
	return false, nil // macOS omits SleepDisabled when unset.
}

const acPower = -1

func (p power) battery() (int, error) {
	text, err := p.read("-g", "batt")
	if err != nil {
		return 0, err
	}
	header, devices, _ := strings.Cut(text, "\n")
	switch strings.TrimSuffix(header, "\r") {
	case "Now drawing from 'AC Power'":
		return acPower, nil
	case "Now drawing from 'Battery Power'":
		for _, line := range strings.Split(devices, "\n") {
			if !strings.Contains(line, "InternalBattery") {
				continue
			}
			prefix, _, found := strings.Cut(line, "%;")
			fields := strings.Fields(prefix)
			if found && len(fields) > 0 {
				n, err := strconv.ParseUint(strings.TrimPrefix(fields[len(fields)-1], "+"), 10, 8)
				if err == nil && n <= 100 {
					return int(n), nil
				}
			}
			break
		}
		return 0, errors.New("could not read internal battery percentage")
	default:
		return 0, errors.New("unrecognized power source")
	}
}

func (p power) lowBattery() (bool, error) {
	pct, err := p.battery()
	return pct != acPower && pct <= 20, err
}

func (p power) setDisabled(disable bool) error {
	value := "0"
	if disable {
		value = "1"
	}
	cmd := exec.Command(p.sudo, "-n", p.pmset, "-a", "disablesleep", value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("could not change sleep settings: noninteractive pmset authorization required: %w", err)
	}
	got, err := p.disabled()
	if err == nil && got != disable {
		return errors.New("macOS did not apply the sleep setting")
	}
	return err
}
