package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func (p power) stay(ctx context.Context, minutes uint64) (err error) {
	disabled, err := p.disabled()
	if err != nil {
		return err
	}
	if disabled {
		return errors.New("sleep is already disabled; refusing to take over")
	}
	low, err := p.lowBattery()
	if err != nil {
		return err
	}
	if low {
		return errors.New("battery is already at or below 20%")
	}
	if minutes > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(minutes)*time.Minute)
		defer cancel()
	}
	// A write can succeed even if its verification fails. Restore in either case.
	defer func() {
		if restore := p.setDisabled(false); restore != nil {
			err = fmt.Errorf("%w. Restore normal sleep with: sudo /usr/bin/pmset -a disablesleep 0", restore)
		}
	}()
	if err := p.setDisabled(true); err != nil {
		return err
	}
	if minutes == 0 {
		fmt.Fprintln(os.Stderr, "Keeping awake without a timer. Ctrl-C to stop.")
	} else {
		fmt.Fprintf(os.Stderr, "Keeping awake for up to %d minutes. Ctrl-C to stop.\n", minutes)
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if disabled, err := p.disabled(); err != nil || !disabled {
			return err
		}
		if low, err := p.lowBattery(); err != nil || low {
			return err
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
	return nil
}

func run(args []string) error {
	p := power{pmset: "/usr/bin/pmset", sudo: "/usr/bin/sudo"}
	switch {
	case len(args) == 1 && args[0] == "status":
		disabled, err := p.disabled()
		if err != nil {
			return err
		}
		fmt.Println("Sleep disabled:", disabled)
		pct, err := p.battery()
		if err != nil {
			return err
		}
		if pct == acPower {
			fmt.Println("Power: AC")
		} else {
			fmt.Printf("Battery: %d%%\n", pct)
		}
		return nil
	case len(args) == 1 && args[0] == "off":
		return p.setDisabled(false)
	case (len(args) == 1 || len(args) == 2) && args[0] == "stay":
		var minutes uint64
		if len(args) == 2 {
			n, err := strconv.ParseUint(strings.TrimPrefix(args[1], "+"), 10, 16)
			if err != nil || n == 0 {
				return errors.New("duration must be 1–65535 minutes")
			}
			minutes = n
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGHUP, os.Interrupt, syscall.SIGTERM)
		defer stop()
		return p.stay(ctx, minutes)
	default:
		return errors.New("Usage: lidstay status | lidstay stay [MINUTES] | lidstay off")
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
