# lidstay

Keep a MacBook awake on battery with the lid closed and no external display.
The [Go CLI](main.go) uses `pmset` to control system sleep.

## Set up lidstay on macOS

1. From this directory, run `go build -o ./target/release/lidstay .`.
2. In Terminal, run `sudo visudo -f /etc/sudoers.d/lidstay`.
3. Add the rule below. Replace `USERNAME` with your macOS short username (run `id -un` to find it).

   ```sudoers
   USERNAME ALL=(root) NOPASSWD: /usr/bin/pmset -a disablesleep 0, /usr/bin/pmset -a disablesleep 1
   ```

This rule lets `lidstay` change the sleep setting without a password prompt.

## Start and stop

From the `lidstay` directory, run `./target/release/lidstay status` to check the sleep setting
and power source. For a timed session, run `./target/release/lidstay stay 5` for five minutes.
Omit `5` to run without a timer. On battery, the session stops when the charge is 20% or less.
Press Ctrl-C to stop a foreground session.

If the process is forcibly killed, its sleep setting can persist. To restore normal sleep,
run `sudo /usr/bin/pmset -a disablesleep 0`.

## Publish a release

In GitHub, open **Releases → Draft a new release**. Choose a version tag such as `v0.1.0`
and select **Publish release**. The tagged commit must contain the
[release workflow](.github/workflows/release.yml).

The workflow tests the CLI and uses [GoReleaser](.goreleaser.yaml) to build two macOS archives.
It attaches both archives and `checksums.txt` to the release. Choose `arm64` for Apple Silicon
or `amd64` for Intel.
