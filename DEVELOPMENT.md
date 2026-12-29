# Development

How to work on InkBread from source and put it on the tablet. Every command
is PowerShell, run from the repository root unless it says otherwise. Every
script also has a twin for macOS and Linux: `test.sh`, `build.sh`,
`deploy.sh <tablet address>` and `common.sh --check`.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows 10 and 11 |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network. Deploying needs the tablet in
developer mode with xovi and AppLoad 0.6.0, reachable over SSH by key; the
shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step.

## Getting the source

```powershell
git clone https://github.com/oernster/InkBread.git
```

```powershell
Set-Location InkBread
```

It builds against the shared module, which `go.mod` reaches through a `replace`
directive pointing at `../reMarkablePro-common`. `build.ps1`, `test.ps1` and
`deploy.ps1` each run `common.ps1` first, which clones the module there when it
is missing. A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

## Testing

```powershell
.\test.ps1
```

[TESTING.md](TESTING.md) says what it runs and how to read the result.

## Building

```powershell
.\build.ps1
```

The steps are the shared module's `build-app.ps1`. In order, it:

1. Runs `test.ps1`; a failure stops the build.
2. Reads `VERSION`.
3. Empties `build\inkbread`.
4. Builds `cmd/inkbread` for `linux/arm64` with no C code into
   `build\inkbread\inkbread`.
5. Scales the logo into the launcher icon with `cmd/genicon`.
6. Writes the AppLoad manifest from `appload\external.manifest.json` plus the
   version.
7. Lists the three files.

## Deploying

Close InkBread first, from its own menu: a running binary cannot be replaced.

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files to `/home/root/xovi/exthome/appload/inkbread/` and
never touches what the app keeps. To be sure the tablet runs what you built,
compare the two hashes:

```powershell
(Get-FileHash build\inkbread\inkbread).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkbread/inkbread"
```

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad,
which hands it over through the `QTFB_KEY` variable. On the tablet it keeps:

| What | Where |
|---|---|
| Articles and pictures | `/home/root/.cache/inkbread/` |
| The log | `/home/root/.cache/inkbread/inkbread.log` |
| The bookmarks | `/home/root/.config/inkbread/state.json` |
| The settings of the tools | `/home/root/.config/inkbread/experiments.json` |
| The notes, one file for each thing written about | `/home/root/.config/inkbread/notes/` |
| My bread: bakes, formulas, starters, feedings and flours | `/home/root/.config/inkbread/mine.json` |
| The copies the reader makes, a folder for each day | `/home/root/inkbread-journal/` |

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkbread/inkbread.log"
```

Its screens can be drawn on a computer:

```powershell
go run ./cmd/screenshot -out build
```

With `-day 2026-12-28` they are drawn as on that day, so the thing of the day stays the same from one drawing to the next.
`-only front,mine-bake` draws those screens alone. The entries in My bread are made up in `internal/ui/shot/samples.go`.

## Changing the data

The lists in `internal/infrastructure/packed/data` are kept by hand. A command holds them to
their published sources: every sentence to its article's revision or to its page. The same
command makes the photographs and `SOURCES.md`:

```powershell
go run ./cmd/packinkbread
```

It changes none of the lists; it stops at whatever its source does not hold and says which. Every
answer is kept in `build\sources`, so a second run asks for nothing twice. The
first asks slowly, as the sites wish. `-kept` asks no site at all: what is not in that folder is
then a failure. One part can be done alone: `articles`, `pages`, `photographs` or `credits`:

```powershell
go run ./cmd/packinkbread -only photographs
```

## Removing it

These delete the app, then everything it kept: bookmarks, notes and My bread included. They cannot
be undone. The copies in `/home/root/inkbread-journal` stay.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkbread"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkbread /home/root/.cache/inkbread"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Needs Wi-Fi the first time" | the article is not kept yet and could not be fetched | turn Wi-Fi on, tap "Read about it" again; the log says why |
| "Wikipedia is busy; try again later" | Wikipedia asked the app to wait | try again later; the rest of the app is not affected |
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address |
| "Copying the app failed" | the binary is in use | close InkBread, deploy again |
| "The old pages are unreadable; they are kept." | a file of notes is damaged | the old file is in `notes`, its name ending in `.unread` |
| "Not saved yet. Done twice leaves it unsaved." | a file of notes could not be written | the log says why; it is tried again at each change |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |

## Versioning

`VERSION` holds the only version. `files.go` embeds it for About, the log and
the name the app gives when it fetches; the build writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git).
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- A rule the app follows is written in [REQUIREMENTS.md](REQUIREMENTS.md)
  first, with a worked example.
- A piece a second app needs moves to `reMarkablePro-common`; it is never
  copied.
- The domain and application layers stay at 100% coverage.
- A golden image is redrawn only for a deliberate change, then looked at.
- What the source does not have is "not known"; nothing is filled in from its
  neighbours.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[TESTING.md](TESTING.md) for the gate.
