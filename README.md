# snip

`snip` is a lightweight region screenshot and annotation tool for Windows 10 and
later. Press **Alt+1** to capture a region, annotate it, then save a PNG, copy
it, or upload it over SFTP and copy the generated link.

## UI previews

These previews are rendered from sample data by the editor's renderer. The
desktop content is synthetic; the toolbar and annotation UI are from the app.

| Editor at 100% | Editor at 150% |
| --- | --- |
| <img src="docs/images/uui/editor-annotations-100.png" width="480" alt="snip editor toolbar, selection, and annotations at 100% DPI"> | <img src="docs/images/uui/editor-annotations-150.png" width="480" alt="snip editor toolbar, selection, and annotations at 150% DPI"> |

The toolbar, palette, dropdown menu, and selection previews at both scales are
in [`docs/images/uui/`](docs/images/uui/). The original previews are preserved
in [`docs/images/uui/before/`](docs/images/uui/before/).

The interface is independently implemented and is not affiliated with or
endorsed by EPAM. EPAM, UUI, and Loveship are referenced only to identify the
design inspiration; snip does not include UUI code or EPAM logos.

## Use

1. Run `snip.exe`. On first launch, it creates `config.yaml` beside the
   executable.
   Run `snip.exe --help` from a terminal to list options. Run
   `snip.exe --version` to print the installed version; when launched without
   a console, it displays the version in a dialog.
2. Press **Alt+1** (or click the tray icon) and drag to select a region.
3. Choose a tool from the toolbar and annotate the selection. Hold **Shift**
   to snap lines/arrows to straight angles or make rectangles/ellipses square
   or circular. Hold **Alt** to dim the surroundings where supported, or
   **Ctrl** to fill rectangles and ellipses.
4. Press **Enter** or double-click inside the selection to confirm. With SFTP
   configured, snip uploads a PNG and copies its link; otherwise it copies the
   image. Use **Save** to save a PNG, or **Esc** to cancel.

When SFTP is configured, start snip to register/update an Explorer menu item.
Then right-click any file and choose **Upload to _host_** to upload it unchanged
with its original file name and copy a link. File data streams to SFTP rather
than being loaded entirely into memory.

Available tools: select, arrow, line, rectangle, ellipse, dim area, pen, text,
text with arrow, pixelate, and crop. Right-click for undo/redo and other actions.

See [hotkeys.md](hotkeys.md) for editor shortcuts and modifier gestures.

## Configuration

Edit the generated `config.yaml` beside `snip.exe`; changes take effect after
restart. The file documents all settings and defaults. In particular:

- `hotkey` sets the global capture shortcut (default `Alt+1`).
- `theme` selects the UI theme: `auto` (default) follows the Windows app theme,
  while `light` and `dark` force a theme.
- `link_template` controls the copied upload URL. `$1` is the file name without
  an extension; `$2` includes the extension. Screenshot uploads use a generated
  name, while Explorer uploads use the selected file name.
- `sftp.host`, `sftp.user`, and `sftp.remote_dir` enable uploads. Use an
  OpenSSH private key (`sftp.private_key`), the default
  `%USERPROFILE%\.ssh\id_ed25519`, or the Windows OpenSSH agent. Host keys are
  checked against `known_hosts`; trusting new hosts automatically is disabled
  by default.
- SSH algorithm preferences include post-quantum hybrid ML-KEM key exchange
  and ML-DSA host keys where supported. Classic algorithms remain as
  compatibility fallbacks; remove them from the configured lists to require
  post-quantum algorithms.

Screenshots are output as PNG only. Saved files default to the Pictures folder.

## Windows resources

The Windows executable manifest is embedded through `snip.rc`. Regenerate
`snip_windows_amd64.syso` from the repository root whenever `snip.rc` or
`snip.exe.manifest` changes. On Ubuntu or Debian, install MinGW-w64 and run:

```sh
sudo apt-get install binutils-mingw-w64
x86_64-w64-mingw32-windres -i snip.rc -o snip_windows_amd64.syso -O coff -F pe-x86-64
```

The `_windows_amd64.syso` suffix makes Go include the resource object when
building for Windows amd64.

## Build and test

Requires the Go version specified in [`go.mod`](go.mod).

```sh
go test ./...
mkdir -p dist
GOOS=windows GOARCH=amd64 go build -ldflags="-H=windowsgui" -o dist/snip.exe .
```

The build uses the Windows GUI subsystem, so starting `snip.exe` does not open
a console window. Builds not produced by the release workflow report `dev`
with `snip.exe --version`.
