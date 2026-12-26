# Phoenix VPN app

The Flutter app: the Windows x64 UI. It holds no VPN logic; it is a client of
the core's dashboard API on loopback (`core/doc/DASHBOARD.md`), authorized by
the `X-Local-Token` header from `local-api.token` in the data folder.

## Desktop model (Windows)

- The app starts the core as a child process, `core\phoenix-vpn-core.exe -app -data-dir
  <data>` (in a `core` folder, so the app is the only program beside it), and stops it on quit (`POST /api/app/exit`, then closing its
  stdin). The core also exits when its stdin closes, so it never outlives
  the app.
- One copy per user: a second copy tells the first to show itself (the
  `phoenix-vpn` mutex), so its data folder (`user-data` beside the exe; the
  installed copy's is `%APPDATA%\phoenix-vpn`) is never shared.
- The tray icon is the app's own (`desktop_integration.dart`), with the state
  in its color and the location it points at in the tooltip. The window
  closing hides it, and the tray's Quit is the only quit that is one, so the
  VPN stays up with the window closed.
- System proxy (WinINET) is the core's to set and reset; TUN needs the admin
  rights the app asks for itself (`tun_service.dart` starts
  `core\phoenix-vpn-tun.exe`, which installs a service the first time).

## Layout

- `lib/main.dart` starts the core, reads its settings, and opens the window.
- `lib/core/` is the dashboard API's client: one file per group of calls,
  plus the models it decodes (`models.dart`, `models_more.dart`).
- `lib/desktop/` is the desktop-specific part: the tray, the close dialog,
  and the single-copy handshake.
- `lib/ui/` is the pages: the overview (the switch and where the traffic
  goes), servers, settings, logs, accounts, and about.
- `lib/l10n/` holds the strings (Persian and English; `app_en.arb` is the
  template). `l10n.yaml` generates `app_localizations*.dart` from them;
  flutter pub get runs the generation.
- `windows/` is the Flutter desktop shell: the runner (window, icon, version
  resources), and `windows/installer/phoenix-vpn.iss`, the installer script.
- `tool/app_icons.py` regenerates the logo, tray, and exe icons from one
  drawing (needs Pillow).
- `test/` holds the unit and widget tests; `flutter test` runs them all.

## Building

`scripts/build-windows.ps1` (at the repository root) builds the app and the
core, then the portable zip and the installer, into `dist\`. See the
repository's README for the prerequisites.
