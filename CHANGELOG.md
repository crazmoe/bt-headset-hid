# Changelog

## Unreleased

- Package updates bring the D-Bus policy up to date (`install -refresh-policy`). Before,
  `bt-headset-hid doctor` reported it as wrong after the update to 1.0.1 until
  `sudo bt-headset-hid install` ran again.

## 1.0.1

Security fixes for computers with more than one local user or untrusted local programs:

- Only BlueZ may hand the daemon a headset connection or take it away (mode ofono).
  Before, any local program could drop a headset or feed in AT commands of its own.
- Only root and the user at the computer (the active session on seat0) may answer or hang up
  calls through the daemon (mode pipewire) or take the headset's audio (mode ofono). After user
  switching, the new user's PipeWire takes over the audio.
- The D-Bus policy opens only the interfaces PipeWire and the session service use. It is
  written by `sudo bt-headset-hid install`; the checks in the daemon apply without it.
- A headset that stops taking data no longer blocks the daemon: writes time out after 5 seconds
  and the connection is closed.
- At most 10 malformed lines from a headset are logged per minute.
- Stricter sandbox of the system service: no capabilities, only `/dev/uhid` and the input
  devices, no kernel logs, clock or hostname, other processes hidden. The package brings it
  as a drop-in for existing installations too.
- Releases have `SHA256SUMS.asc`, the checksums signed with the key of the package repository;
  `docs/ADVANCED.md` shows how to check a tarball with it.
- More fuzz tests (headset line reader, AT command sequences, uhid events), run in CI.

## 1.0.0

First stable release; no problems were reported during the beta. Reports of headsets and softphones that work,
or do not, are still welcome as a
[GitHub issue](https://github.com/crazmoe/bt-headset-hid/issues).

- License notices of the third-party code built into the program (the D-Bus library godbus and
  the Go standard library, under BSD licenses) in `THIRD_PARTY_LICENSES`, shipped in the
  archives and packages; the deb package also has `/usr/share/doc/bt-headset-hid/copyright` in
  Debian's machine-readable format, the rpm package marks the license files as `%license`. The
  build stops when a dependency's notices are missing.
- The system service runs in a systemd sandbox (read-only system, no home directories, only
  D-Bus and Bluetooth sockets, filtered system calls), as it reads AT commands from a remote
  device. The package adds it as a drop-in, so services set up by older versions get it too.
- `uninstall` (and removing the package) also removes the udev rule, D-Bus policy and module
  file when systemd is not running, e.g. in a container.
- Built with Go 1.27; Go 1.24 no longer gets security fixes. Dependencies updated.
- CI: checks `gofmt`, runs `staticcheck`, `govulncheck` and `shellcheck`, and builds the
  packages and installs and removes them in Debian and Fedora on every change.
- Code: the commands `doctor`, `wireplumber` and `session` moved from `cmd/` into the packages
  `sysfacts`, `wpsetup`, `session` and `i18n`, with tests; no change in behaviour except that
  `wireplumber` rejects a wrong `-profile` before it writes anything.

## 0.6.1

- Battery level of the headsets: in modes ofono and hfp the daemon reads it from the headset
  (HFP indicators `AT+BIEV`, Apple's `AT+IPHONEACCEV`, Plantronics' `AT+XEVENT=BATTERY`) and
  reports it to BlueZ as a battery provider, so the desktop's Bluetooth settings show it; in mode
  ofono it is also published for the user service. The tray menu shows it next to each connected
  headset, and a notification warns once below 20 %.

## 0.6.0

- The user service no longer keeps a CPU core about 15 % busy: it answered every change in
  PipeWire with `pw-dump`, whose own connection is such a change, so it ran three times a second
  without end. It now reacts only to changes of nodes, devices and the default devices.
- `doctor` (and so the user service's notifications and tray icon) finds an older copy of the
  program, e.g. in `/usr/local/bin` from an installation before the package, that the shell or
  the service runs instead of the package's, and says how to remove it.
- Tray icon of the user service: shows whether a headset is connected, a call and the problems
  `doctor` finds (click one for the fix), lets you tick the headsets used for calls, check the
  setup now and open the help. Desktops with a tray (KDE, Xfce, Cinnamon, MATE, LXQt, waybar;
  GNOME with the AppIndicator extension, as in Ubuntu) show it. In mode hfp the user service now
  keeps running for the icon and the checks.
- The README is now a short guide in three steps for non-technical users; the modes, setup
  without the package or by hand, troubleshooting and development moved to `docs/ADVANCED.md`
  (German: `docs/ADVANCED.de.md`), which the packages and tarballs also ship.

## 0.5.0

- New `bt-headset-hid doctor`: checks the service, Bluetooth, the paired headsets, programs that
  get in the way (oFono, hsphfpd, ModemManager, PulseAudio), PipeWire, the WirePlumber
  configuration and known errors in the service's log, and prints the command that fixes each
  problem, in German or English after the desktop language. `install` points to it at the end.
- `install` and `bt-headset-hid wireplumber` ask which headsets to set up when several are
  paired, instead of setting up none; without a terminal they take the connected ones, or all.
- Modes pipewire and ofono: the user service `bt-headset-hid-session` now points the
  `bt-headset-hid` speaker and microphone at the call audio of the connected headset while
  everything runs (`target.object` in PipeWire's metadata), instead of WirePlumber rules that
  renamed the call audio of every headset. The headsets are a list in
  `~/.config/bt-headset-hid/headsets`, and changing it needs no restart of PipeWire or
  WirePlumber. With `-profile phone` the user service puts the headsets in the phone profile.
  `bt-headset-hid wireplumber` removes the old rules and restarts PipeWire only when one of its
  files changed.
- Modes pipewire and ofono: a headset paired after `install` is set up by itself, without a
  restart; the user service `bt-headset-hid-session` adds it. Headsets that were already
  paired when the headsets were last set up stay left out (`~/.config/bt-headset-hid/known-headsets`).
  The user service therefore now also runs with `-profile phone` and without a headset yet.
- Modes pipewire and ofono: a headset you unpair is taken out of the configuration by itself,
  without restarting anything, and stays out if paired again.
- `bt-headset-hid wireplumber` only asks to restart the daemon when the mode changed.
- The deb and rpm packages set themselves up: the package installs the system part in the mode
  that works here, and its user service `bt-headset-hid-session`, enabled for every user, sets up
  each user's PipeWire right away for the users logged in and at login for the others.
  `sudo bt-headset-hid install` is only needed to change the mode. `bt-headset-hid wireplumber
  -remove` keeps the user service from setting it up again.
- `install` no longer asks for the mode: it keeps the mode of an earlier installation, else takes
  `ofono`, or, if the oFono service runs or PipeWire lacks its oFono backend, `pipewire` (when
  PipeWire handles it and ModemManager is not in use) or `hfp`, and says why. `-mode` still
  chooses it. New `-system-only` skips the user's PipeWire, for the package.
- Desktop notifications from the user service: when it set up PipeWire or a newly paired
  headset, and for each new problem that `bt-headset-hid doctor` would report, with the fix.
- Package repository for apt and dnf on GitHub Pages, built from the packages of all releases.
  Once the repository key is in place, the packages add the repository, so later versions come
  with the system updates (see docs/REPOSITORY.md).

## 0.4.0

- New mode `ofono`: bt-headset-hid handles the headset itself as in mode hfp (all buttons,
  including redial and volume) and poses as oFono, so PipeWire's oFono backend fetches the call
  audio from it, in wideband (mSBC) where headset and adapter support it. ModemManager keeps
  running, so mobile broadband (WWAN) works next to bt-headset-hid, and PipeWire 1.0 needs no
  fix. Several headsets can be connected at once. `install -mode ofono` sets it up and starts
  ModemManager again if mode pipewire had stopped it.
- Modes hfp and ofono: BlueZ now also connects HFP to the headset itself, for headsets that
  wait for the computer instead of connecting HFP on their own.
- ofono is the default mode now (`install` recommends it, `-mode` defaults to it); pipewire
  stays as an alternative.
- ofono mode: the call goes to the headset you answer or dial on, so the default output can be
  another device, e.g. a Bluetooth speaker. While it rings no headset is switched yet.
- `bt-headset-hid wireplumber` without `-mode` keeps the mode set up before instead of
  switching to pipewire.

## 0.3.0

- pipewire mode: only the headset bt-headset-hid serves starts in the phone profile; other
  Bluetooth headphones and speakers keep music (A2DP) again. `bt-headset-hid wireplumber`
  keeps the headsets set up before and takes `-headset` to change them.
- pipewire mode: several headsets, e.g. one for the office and one for home:
  `-headset XX:XX:XX:XX:XX:XX,YY:YY:YY:YY:YY:YY`. The `bt-headset-hid` speaker and microphone
  use whichever of them is connected.
- pipewire mode: the headsets play music (A2DP) between calls. For a call the new user service
  `bt-headset-hid-session` pauses media players (MPRIS), switches the headsets to the phone
  profile, and afterwards switches back and resumes them. `-profile phone` keeps them in the
  phone profile all the time instead. With two headsets connected, only the one chosen as
  output in the sound settings switches, so the call goes where the music plays. WirePlumber's
  own switch to the phone profile, which switched every Bluetooth headset, is turned off then.

## 0.2.0

- Release packages: `.deb` and `.rpm` for amd64 and arm64 in addition to the tarballs.
  The package puts the program in `/usr/bin`; `sudo bt-headset-hid install` then sets it up,
  and removing the package undoes that.
- pipewire mode: the headset only offers the phone profile, with a fixed speaker and microphone
  named "bt-headset-hid".
- pipewire mode: the headset's play/pause key becomes the call button; `-grab-media-keys`
  takes the media keys away from the media player.
- pipewire mode: a short off-hook before ringing is ignored.
- `install` refuses pipewire mode with PipeWire before 1.2; `contrib/pipewire-1.0-fix.sh`
  fixes PipeWire 1.0.x on Debian/Ubuntu.
- ModemManager emulation: Introspectable, InterfacesAdded and godbus 5.2 compatibility.
- Logs call state changes and the softphone's LED reports.

## 0.1.0

First pre-release: HID telephony device over `/dev/uhid`, modes `pipewire` and `hfp`,
`install`, `uninstall` and `wireplumber` commands, tarballs for amd64 and arm64.
