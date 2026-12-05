# timers

[![CI](https://img.shields.io/github/actions/workflow/status/AndrewWPhillips/timers-wails/ci.yml?branch=main&label=CI)](https://github.com/AndrewWPhillips/timers-wails/actions/workflows/ci.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/AndrewWPhillips/timers-wails)](go.mod)
[![Last commit](https://img.shields.io/github/last-commit/AndrewWPhillips/timers-wails)](https://github.com/AndrewWPhillips/timers-wails/commits/main)
[![License: MIT](https://img.shields.io/github/license/AndrewWPhillips/timers-wails)](LICENSE)
[![Wails v3](https://img.shields.io/badge/Wails-v3-red)](https://v3.wails.io)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-blue)](#development)

I wrote this countdown timer in Go as an experiment, but it is useful. I've never 
been happy with the Windows timer, nor any timer app I have tried on Linux or Android.

I previously tried this 5 years ago using the Go "Fyne" package - see
https://github.com/AndrewWPhillips/timers.  This one instead uses **Wails**
version 3 (currently in Beta) which works really well.

## Features

Specifically, the features I have always wanted is to be able to:
* simply and quickly start a new timer
* have any number of timers running simultaneously
* configure any number of named presets
* make it obvious when a timer has finished
* but alarms must NEVER interrupt, (no "bring to front")

![Screen Shot showing timers running](./screen_shot.png)

## Addition History

### What's New

* Settings icon on the title bar
* General settings in separate dialog from presets
* simple reordering of presets by dragging
* Always On Top option in the windows menu

### Repeating Timers

* make a repeating timer by selecting the "rep" check box at any time

## Sharing timers between devices

Running timers can be shared between your computers (Windows, Linux, macOS) through a folder
that another tool, such as [Syncthing](https://syncthing.net) or Dropbox, keeps in step.
Timers does no networking itself.

1. In Settings, under *Share timers*, choose the same synced folder on each device and give each device a name.
2. Starting, pausing, resuming, restarting, renaming, dismissing and deleting a timer on one device is applied
   on the others within a few seconds. A timer rings on every device and dismissing it on one silences all.
3. A timer that finished while a device was off rings when that device next starts, unless it was dismissed,
   paused or deleted elsewhere in the meantime.

Presets, alarm sounds and other settings stay on each device. Each device appends to its own
`<name>-<id>.jsonl` file in the folder (so the sync tool never has a conflict to resolve), and entries for
timers idle for more than 100 hours are removed. Keep the devices' clocks accurate (NTP): timers end at an
absolute time.

### Simpler timer start

* just drag with the mouse to quickly set hour/min/sec values
* show end time as you adjust the time controls
* on start the name field is automatically selected - so you can quickly change the description 

### Sounds

* silent option - only flashes the title bar and task bar icon
* built-in alarm sound can be overridden using a sound file
* choose start and end volume and ramp-up time

### Restart

* all timers resume after program/OS restart
* option to run on OS start
* window position is restored after reopen

## Development

I used Claude Code to create the app using Go (golang) with [Wails v3](https://v3.wails.io) specifying 
a TypeScript / Vue 3 frontend.

I thoroughly inspected Claude's Go code but left the TS/Vue stuff to Claude.

I have tested it on Windows and made some fixes.  I have also tested it on Linux 
(required upgrading to Ubuntu 24.04 LTS to build).  I might try building an Android
version soon.

### Windows version

I did a bit of work to make the alarm work the way I want on Windows.  It flashes the
window and the taskbar button whether, or not, the window is focused.  I used the cool
ability of Wails to directly manipulate native windows (HWND) - see flash_windows.go.

## Design

Here are some notes from Claude...

**Deadlines, not countdowns.** A running timer stores an absolute deadline;
remaining time is always derived from it, never decremented on a tick. Dropped
frames, a throttled webview, machine sleep and full restarts therefore need no
special handling — whatever the gap, the arithmetic still comes out right.

**Go owns the truth, the frontend owns the smoothness.** Go holds authoritative
state and decides expiry. The frontend renders countdowns locally from each
deadline, so there is no per-timer, per-tick traffic across the bridge: one
shared 10Hz clock drives every card, and N timers cost one reactive dependency
rather than N loops. Go emits only discrete events — a timer expiring, or a
batch of them expiring together after the machine wakes.

**Expiry is one reconciliation pass**, not a `time.AfterFunc` per timer. Every
200ms the engine expires whatever is overdue. A machine that slept through six
deadlines expires all six on the next tick, and a timer whose deadline passed
while the app was closed expires during the restore.

**State is written on each transition**, not on a schedule. A running timer's
stored deadline never changes, so there is nothing to save between transitions —
and a hard kill still leaves the file correct. Writes go via a temp file and a
rename, so an interrupted save cannot truncate the settings.

Settings live in `%AppData%\timers\timers.json` (or the platform equivalent of
`os.UserConfigDir()`).

## Layout

```
main.go              app and window wiring, event registration
timerservice.go      the Wails-bound service — a thin adapter over the engine
alarm.go             serves a user-chosen alarm sound to the webview
internal/timer/      the countdown engine: state machine, expiry, restore
internal/settings/   presets, alarm settings, atomic JSON persistence
frontend/src/        Vue 3 + TypeScript UI
```

The engine and the settings store have no Wails dependency, so both are unit
tested directly:

```bash
go test ./...
```

Note that `go build ./...` fails on `build/ios`, which is Wails template
scaffolding for iOS packaging: a `package main` with no `main` function that is
only meant to be compiled as part of an iOS build. `wails3 task build` and
`go test ./...` are unaffected.

## Running

```bash
wails3 task dev
```

Build a release binary into `bin/`:

```bash
wails3 task build
```

There is also a headless server build, handy for testing the backend in a
browser without a native window:

```bash
wails3 task run:server
```
