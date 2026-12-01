# Updating TideContacts

TideContacts updates itself the way TideMail and Tide do: it looks for a newer
GitHub release, downloads the archive for your platform, **verifies it against the
release's `SHA256SUMS`**, and replaces the program in place. A copy installed by a
package manager is never replaced; you are shown the package's own upgrade command
instead.

## Privacy

TideContacts makes **no network request unless you ask for one**. The check is off
by default. When it runs it contacts `github.com` only (the releases API and the
release assets), sends no data about you or your records, and sends a generic
`User-Agent`. Turn on the startup check in Settings → Updates, or in `config.toml`:

```toml
[updates]
check_on_startup = false   # true: look for a release when you start, at most every check_interval_hours
check_interval_hours = 24  # 1 to 720
```

Nothing is ever installed without you pressing Enter or passing `--yes`.

## In the app

* `U`, or Settings → Updates → Check for updates, opens the update window.
* **Enter** installs; **d** dismisses that version's status-bar notice; **r** checks again.
* After installing, **Enter** restarts into the new version, or **Esc** keeps working
  and uses it next time. Your data is not touched by an update.
* With "Check on startup" on, a newer release shows `update vX.Y.Z [U]` in the status bar.

## From the shell

```sh
tidecontacts update check            # JSON: current, latest, available, and any package command
tidecontacts update install --yes    # replace this program with the latest release
tidecontacts --version
```

## Where it installs

| How you installed it | What an update does |
|---|---|
| `install.sh`, or an earlier self-update (`~/.local/bin`) | Replaces the program in place. |
| A directory you cannot write to | Installs to `~/.local/bin/tidecontacts` and names the older copy that comes first on `PATH` so you can remove it. |
| pacman (including the AUR) | Names the package and shows `sudo pacman -Syu PKG`, or `yay -S PKG` / `paru -S PKG` for a foreign (AUR) package, because `pacman -Syu` silently skips those. |
| apt or dnf | Shows `sudo apt install --only-upgrade PKG` or `sudo dnf upgrade PKG`. |
| Nix | Shows `nix profile upgrade tidecontacts`; the store is read-only. |
| `go build` or `go install` from a checkout | A development build: it reports that there is nothing to compare and never checks. |

Windows is not supported by the in-app updater; download the archive by hand.

## Installing the first time

```sh
curl -fsSL https://raw.githubusercontent.com/allisonhere/tidecontacts/main/install.sh | sh
```

The script installs into `~/.local/bin` (set `INSTALL_DIR` to change it), checks the
download against `SHA256SUMS`, and runs the new binary before it replaces anything.

## Professional

The updater replaces only the `tidecontacts` program. The Professional extension is a
separate program that you approve by its checksum, and it has its own updater with the
same checks (`tidecontacts sales check-update` / `install --yes`, from its own GitHub
releases). The host keeps a replaced extension disabled until you run
`tidecontacts extensions enable pro-sales` again; nothing approves it for you.

## Publishing a release (maintainers)

1. Add a `## vX.Y.Z` section to `CHANGELOG.md`; it becomes the release notes.
2. `git tag vX.Y.Z && git push origin vX.Y.Z`.
3. `.github/workflows/release.yml` builds `tidecontacts-{linux,darwin}-{x86_64,aarch64}.tar.gz`
   with the version stamped in (`scripts/build-release.sh`), writes `SHA256SUMS`, and
   publishes them. The updater refuses a release that has no `SHA256SUMS`.

Versions must look like `v1.2.3`. Anything else (a branch build, a pseudo-version) is
treated as a development build.
