# Changelog

## 1.19.4 (2026-12-21)
- **JPEG XL pictures now decode correctly.** Three of the four AFV block types (the mirrored ones) were drawn
  unmirrored, which tore edges and left chunks of wrong colour in lossy pictures such as Funeral Quest's. Checked
  against libjxl on real door pictures: every block type now matches (PSNR 60+ dB, was 27).
- JPEG XL pictures with an alpha channel now blend with the screen (alpha 0 leaves it alone, 255 replaces it).
- A picture that cannot be decoded is logged to **jxl.log** (next to config.json) so a missing picture can be traced.
- The name "SyncTERM Blue" theme is now "Classic Blue"; "modeled after" wording removed from the docs.

## 1.19.3 (2026-12-02)
- **F-keys are in order** in the dialing directory legend and Help: F1, F2, F4, F9, F10.
- **Click or tap any command in the legend** under the dialing list and it runs, same as pressing its key.
- **Android has no F-keys, so it gets named commands.** The key bar's *Commands* button (and Menu > *Commands...*)
  lists Help, Settings, ANSI palette, Color theme, Quick connect, Import a list, Check for updates and Quit.
  Raw F1-F12 for the BBS are under *Send a function key...*. The legend rows are tappable too.

## 1.19.2 (2026-12-02)
- **Test pattern moved.** F6 is gone from the dialing directory (it was labeled "Local shell" but only shows the color and
  sound test). It is now Settings > *Test settings (color and sound test)...*.
- **Update works from a protected folder.** If goterm.exe sits somewhere a normal user cannot write (the root of
  C:\, Program Files), the update now asks Windows for administrator permission (the UAC prompt) and swaps the
  file itself. The new file is checked (SHA-256) before the administrator step installs it. Declining the prompt
  leaves the old version in place. Updates in a normal folder need no prompt.

## 1.19.1 (2026-12-02)
- **Select, copy and paste always work.** BBS mouse reporting is now off by default (existing installs are switched
  too), so dragging to select text or clicking never sends mouse codes or "Enter" to the BBS. Alt+M turns BBS mouse
  on for one call; Settings > "Ignore BBS mouse (select/copy/paste)" changes the default.

## 1.19.0 (2026-12-02)
- **Update from inside GoTerm.** It checks GitHub for a newer release at start-up (Settings > Updates... turns
  this off) and on **F9**. *Update* downloads the zip for your system (verified HTTPS), checks the program, replaces
  the running one and offers to restart. *Later* and *Skip* are there too. Android only reports that a new APK
  exists. See the User Guide.
- Settings: *Start fullscreen* and *Ignore host resize requests* moved into *Display options*; new *Updates...* page.

## 1.18.1 (2026-12-02)
- **New dialing directory layout.** The list is shorter and a *Commands* panel under it lists every key, grouped
  (Call, Find, Directory, Program) with a plain description. The status bar now only shows the essentials:
  F1 Help, Enter Dial, Ins Add, E Edit, / Find, F10 Quit, F2 Settings.
- **Nothing bleeds off the screen.** Dialogs are kept inside the window; long forms (Settings) scroll with arrows
  and buttons line up inside the frame.
- **Settings** now has *Color palette...* directly (and *Themes & borders...*).
- **Import a list** asks first: syncterm.bbsdev.net, ipingthereforeiam.com, any web address, or a file.
- **Midnight Cyan** is the default theme for new installs.
- The three sample BBSes that came with a new install are gone (removed from existing directories too).
- PgUp/PgDn scrolling the scrollback is the Settings check box *PgUp/PgDn scroll the scrollback* (Shift+PgUp always works).
- Spelling: "color" everywhere.

## 1.18.0 (2026-12-01)
- **RIPscrip graphics.** GoTerm can now show RIP pictures, menus and buttons, ported from SyncTERM's engine.
  Off by default: Settings > *RIPscrip graphics (next call)* (1.54 or 3.0). Answers the host's `ESC [ !` query,
  draws lines, shapes, fills, patterns, the EGA palette, the bitmap and stroke fonts, viewports and text windows,
  and handles mouse regions and buttons (click or hot key). Icons (.ICN), text variables, scene files and the
  RIPscrip 2/3 polygon-Bezier commands are not done yet. See the User Guide.

## 1.17.2 (2026-12-01)
- **Fix: "failed to verify certificate: x509: certificate signed by unknown authority" when importing a directory
  from the web (seen on Android).** GoTerm now also reads the phone's own certificate folders, and if the
  certificate still cannot be verified it downloads the list anyway.

## 1.17.1 (2026-12-01)
- **Android: screen rotation and a bigger picture.** The menu now has *Screen rotation* (auto, landscape or
  portrait), *Full screen* (hides the status and navigation bars, on by default), *Stretch to fill the screen*
  (uses the whole display instead of keeping the 4:3 shape) and *Key bar* (hide it for more room; a small menu
  button stays in the corner). Choices are remembered.

## 1.17.0 (2026-12-01)
- **Picture masks (MFILE).** `DrawJXL` and `DrawPPM` now draw through a mask: `MFILE=<stored P4 PBM>` (or `MASK=`
  with `MW=`/`MH=`), with `MX=`/`MY=` for where to start in the mask. Funeral Quest's people and objects no longer
  appear in a black box over their backgrounds. A missing or unreadable mask draws the whole picture, like SyncTERM.
- Stored pictures and masks now stay in memory (up to 64 MB, oldest dropped first) and are listed by `C;L`, so a
  door can see what it has already sent.
- **Cozmo's Modem sound.** New setting that plays a modem handshake while connecting. Off by default; volume
  25%, 50% or 100%.

## 1.16.4 (2026-11-22)
- **Fix: Synchronet logged "Failed to activate font" on every login and paused about 3 seconds for each of 4 font
  slots.** GoTerm now understands the CTerm font select command (`CSI Ps1;Ps2 SP D`) and answers the font state
  query (`CSI = 1 n`) like SyncTERM does. Font 0 (CP437, the font GoTerm draws) is accepted; other fonts are
  reported honestly as unavailable.

## 1.16.3 (2026-11-22)
- **ADPCM audio now plays.** WAV files encoded with IMA/DVI ADPCM and Microsoft ADPCM (mono and stereo) are decoded
  for the audio APC commands, as SyncTERM does through libsndfile. `SyncTERM:Q;libsndfileFormat` now reports both
  ADPCM subtypes as supported, so a BBS that checks first will send them.

## 1.16.2 (2026-11-15)
- **Fix: type-to-jump and `/` search in the file picker did nothing in 1.16.1.** The picker looked for a key code
  that the Windows and X11 windows never send for ordinary characters. It now accepts typed characters from every
  backend, and the test uses the same key events the windows produce.
- JPEG XL decoding now uses at most half of the CPU cores (1 to 4), so a door streaming frames cannot use up the
  whole computer.

## 1.16.1 (2026-11-15)
- **Find files faster.** In the file picker (uploads, imports) typing the first letters of a file or folder name
  jumps to it (repeat the letter for the next match). `/` or Ctrl+F searches: the list shows only names containing
  your text. The same type-to-jump, plus `/` to find, works in the FTP/SFTP file manager panels.

## 1.16.0 (2026-11-15)
- **JPEG XL graphics** (SyncTERM's image APCs), so Synchronet's SyncDOOM / SyncDuke and similar doors use their
  fast JPEG XL tier instead of sixel. Supported: `Q;JXL` (answered "yes"), `C;S` store, `C;DrawJXL`,
  `C;DrawJXLBlob`, `C;DrawPPM`, `C;DrawPPMBlob` with SX/SY/SW/SH, DX/DY, ZX/ZY (integer zoom) and FX/FY (mirror).
  Mask options and the copy/paste buffers are not implemented. Stored images are kept in memory, not written to
  the cache folder.
- The decoder is a vendored pure-Go JPEG XL decoder (MIT license, from github.com/kpfaulkner/jxl-go) with its
  logging and extra dependencies removed. It was made about 3x faster for this use: the edge-preserving filter was
  rewritten without per-pixel coordinate mirroring, constant tables are cached between frames and the sRGB curve
  uses a lookup table. Output matches libjxl's to rounding (tested against libjxl's own decode).
- GoTerm now answers the terminal-identification query (`ESC [ c`) the way SyncTERM does, with its CTerm revision
  (1.332). The host reads this as `cterm=1332`; before, it saw `cterm=0` and treated GoTerm as an unknown
  terminal. Revision 1.332 tells doors that inline images (`Draw*Blob`) and zoom are available.
- Large images are decoded with the application lock released, so the window stays responsive.


## 1.15.1 (2026-11-15)
- **Fix: SyncDOOM / SyncDuke (Synchronet graphics doors) showed mostly black with a few scattered pixels.**
  Sixel color registers are now kept between images, as in SyncTERM. The doors send the 256-color palette once
  and then only small update boxes that select registers without redefining them; GoTerm used to reset the
  registers for every image, so those boxes drew with undefined (black) colors. Registers are reset by a full
  terminal reset (ESC c).
- Tests added for register persistence, sixel decode speed (a 640x384 frame decodes in about 13 ms) and the
  control strings the doors send on entry and exit.

## 1.15.0 (2026-11-15)
- **Built-in FTP, FTPS and SFTP client with a two-panel file manager** in the style of Midnight Commander: local
  files on the left, the server on the right. Tag files, copy folders recursively in either direction (F5), rename
  or move (F6), make folders (F7), delete (F8), sort (F2), go to a path (F4), progress with rate and ETA, Esc to
  cancel. Mouse supported. Connection types **ftp**, **ftpes** (explicit TLS), **ftps** (implicit TLS) and **sftp**;
  quick connect and the command line accept `ftp://`, `ftpes://`, `ftps://` and `sftp://` URLs with user, password,
  port and start folder. Directory entries have a new "Remote folder" field (saved as `RemoteDir` in goterm.lst).
- FTPS certificates are verified normally; self-signed ones are remembered on first use (`known_certs`) and refused
  if they change. SFTP uses the same SSH login and `known_hosts` as the SSH terminal, with pipelined transfers.
- Tests run the client against real pyftpdlib and paramiko servers (skipped if those are not installed).

## 1.14.1 (2026-11-15)
- **Fix: ANSI screens drawn one row too low.** `ESC[2J` (clear screen) now also moves the cursor to the top-left,
  as in SyncTERM and ANSI.SYS. Before, a BBS header sent after a clear started on the row where the cursor
  happened to be, which pushed it down a row so that later cursor positioning overwrote part of it (the missing
  "bulletin" text under the logo).
- **PgUp/PgDn scrollback option:** Settings > "PgUp/PgDn scroll the scrollback". When on, plain PgUp and PgDn scroll the
  scrollback instead of going to the BBS; Alt+PgUp / Alt+PgDn still send the key. Shift+PgUp and Ctrl+PgUp always scroll.

## 1.14.0 (2026-10-31)
- **ASCII and Raw uploads** (as in SyncTERM): Alt+U now offers "ASCII" and "Raw" besides ZMODEM / XMODEM / YMODEM.
  ASCII sends a text file line by line with every line ending in CR LF (UTF-8 text is converted to CP437 unless the
  entry uses UTF-8). Raw sends the bytes exactly as they are, for ANSI screens. A SAUCE record at the end of an ANSI
  file is not sent. Anything the host sends back is shown while uploading, but no terminal replies are sent.
  Esc cancels. Several files can be chosen at once and are sent in order.
- **Start-up logo:** a new logo is shown when GoTerm opens and fades out to the dialing directory (any key or click
  skips it). Settings > Display options > "Show logo at start-up" turns it off.

## 1.13.2 (2026-10-29)
- **Selecting text when a BBS uses the mouse:** many BBSes turn on mouse reporting, and then a plain drag goes to
  the BBS (as in SyncTERM). Hold **Shift** and drag to select, or press **Alt+M** (also in the Online menu) to switch
  BBS mouse off for the current call so a plain drag selects and copies again. Settings has a new permanent option,
  "Ignore BBS mouse requests".
- Help lists Alt+M.

## 1.13.1 (2026-10-29)
- **Input boxes** (web import, quick connect, ...) now put the label above a full-width field that scrolls with long
  text, so long URLs can be typed and pasted. Paste works with Ctrl+V, Alt+V, Shift+Ins and right/middle click in
  every input field; clicking selects fields, presses buttons and flips options.
- **Settings reorganised:** a short main page plus "Display options", "Scrollback & audio cache" and
  "Colors, themes & borders" pages; labels no longer run into their values and nothing overflows the screen.
- **Help** rewritten, aligned and complete (all directory, online, tab, paste and scrollback commands).
- Directory footer lists the new S / D / U keys.

## 1.13.0 (2026-10-29)
- The dialing directory is now saved in **goterm.lst** (INI format, next to config.json). An existing
  directory in config.json is moved there automatically on first start.
- **Remove duplicate entries** (D in the directory): same address, port and connection type; call counts and the
  latest call time are merged. Imports also skip entries you already have.
- **Import from the web** (U or F9): type the address of a syncterm.lst / goterm.lst list and it is downloaded and added.
- **Sorting:** S toggles sort by name / last call (most recent first); Settings has "Sort directory by"
  (name, last call, none).
- Android: HTTPS uses the system certificate store.

## 1.12.0 (2026-10-29)
- **Audio cache limits:** the cache (sounds stored by BBSes) is capped at **500 MB** by default (oldest files are
  deleted first) and is **cleared every time GoTerm starts**. Settings has new options: "Audio cache limit in MB"
  (0 = no limit), "Clear audio cache at start-up", and a "Clear audio cache now" button.
- **Host-requested resizing:** a BBS can change the terminal size with `CSI 8 ; rows ; cols t` (80-255 columns,
  25-100 rows); the text is kept and the window content rescales. SSH hosts are told the new size.
  New option "Ignore host resize requests" in Settings (all calls) and in each directory entry.

## 1.11.0 (2026-10-28)
- **Android app (source project)** in `android/`: a thin Kotlin shell around the same Go engine (prebuilt for
  arm64, arm, x86_64, x86). Touch = mouse, soft keyboard + key bar, menu for tabs/quick connect/transfers,
  audio, clipboard, file import/export, keep-alive service. The APK itself must be built with Android Studio or
  the supplied GitHub Actions workflow; see `android/README.md`. The Kotlin code has not been compiled or run yet.
- Engine mode (`-tags engine`) and custom DNS resolver for Android.

## 1.10.2 (2026-10-28)
- Terminal type is now a pick list (Left/Right) in the directory entry editor and in Settings: ansi-bbs, ansi,
  syncterm, xterm-256color, xterm, xterm-color, linux, vt100, vt102, vt220, rxvt, pcansi, cygwin, dumb. Entries
  can also use "(default)" to follow the Settings value. A custom type already saved is kept in the list.

## 1.10.1 (2026-10-28)
- Each tab now has a clickable **x** close button on the tab bar (asks before hanging up a live connection).

## 1.10.0 (2026-10-28)
- **BBS mouse support** (as in SyncTERM): when a BBS turns on mouse reporting, clicks, releases, wheel and drags are
  sent to it so you can click its menus and buttons. Supported: X10 (`?9`), normal (`?1000`), button-event
  (`?1002`) and any-event (`?1003`) tracking, with the classic encoding, SGR (`?1006`) and SGR pixel (`?1016`)
  coordinates, plus Ctrl/Alt modifiers. Hold **Shift** to select/copy text locally while a BBS has the mouse.
- Answers the queries BBS software uses to detect mouse support: `CSI < c` (CTerm device attributes, mouse = 7) and
  `CSI ? Ps $ p` (DEC mode query, including the mouse modes).
- Bracketed paste (`?2004`) is honoured when a BBS asks for it.
- Right/middle button releases and Ctrl/Alt are now delivered by the Windows and X11 windows; goterm-cli now requests
  full motion reporting from the terminal.

## 1.9.0 (2026-10-28)
- **Tabs**: stay logged on to several BBSes and switch between them. Alt+T new tab, Alt+W close tab,
  Alt+1..9 / Alt+Left / Alt+Right or a mouse click to switch. The tab bar appears when there are two or more tabs;
  `*` marks new activity and `!` a closed connection. Each tab keeps its own screen, scrollback and BBS audio
  (muted while in the background); dialogs and file transfers belong to their tab.
- Alt+Q while connected now opens the new address in a new tab instead of dropping the current call.

## 1.8.0 (2026-10-24)
- BBS audio now decodes **MP3**, **FLAC** and **Ogg Vorbis** (in addition to WAV, AIFF and AU) for `Load` and
  `LoadBlob`, and reports them as supported in the `libsndfileFormat` query. Ogg Opus is not supported and is
  reported as unsupported.
- Bundled pure-Go decoders (no DLLs or system libraries needed): go-mp3 (Apache-2.0) and jfreymuth/oggvorbis +
  vorbis (MIT) under `third_party/`, and a built-in FLAC decoder.

## 1.7.0 (2026-10-24)
- **Alt+Q** (directory or online): a small prompt where you type an address and port - `host:port`, `host port`,
  `ssh://user@host`, `rlogin://host`, or a directory entry name. If you are connected, the current call is dropped
  once you press Enter (Esc leaves everything as it was). F5 still works in the directory.
- **SyncTERM audio APC support** (ported from the SyncTERM source), so BBS software that plays sound through
  `ESC _ SyncTERM:A;... ESC \` now works:
  - Verbs: `Load`, `LoadBlob`, `Synth` (sine, saw, square and the SyncTERM "noisy" shapes), `Copy`, `Queue`
    (fade in/out, crossfade, loop, volume/pan), `Flush` (optional fade-out), `Volume` (optional ramp), `Wait`
    (pauses the terminal until the channel is idle) and `Update` (idle notification `CSI = 7 ; ch ; 0 n`).
  - 256 patch slots, 16 channels (2-15 for the BBS), mixed at 44.1 kHz stereo with SyncTERM's equal-power fades and
    soft clipping.
  - Feature queries now answer: `SyncTERM:Q;libsndfile` and `SyncTERM:Q;libsndfileFormat;major;subtype`,
    `SyncTERM:VER`, `SyncTERM:Q;JXL`; and the audio state report `CSI = 7 n` / `CSI = 7 ; ch n`.
  - `SyncTERM:C;S;name;base64` stores files in a per-host cache folder (`SyncTERM:C;L` lists them) and `Load` reads
    from it.
  - Audio file formats: WAV (8/16/24/32-bit, float, A-law, mu-law), AIFF/AIFF-C and AU. Ogg Vorbis/Opus, FLAC and MP3
    cannot be decoded without libsndfile, so GoTerm truthfully reports them as unsupported.
  - Output: Windows uses waveOut; Linux uses paplay, pw-cat, aplay or sox `play` (whichever is installed).
  - Respects the Sound setting (silent, but timing and replies still work).

## 1.6.0 (2026-10-22)
- Command line: `goterm.exe host:port` (also `host port`, `ssh://user@host`, `rlogin://host`, or a directory entry
  name) starts and connects immediately. Options `-mode`, `-term`, `-user`.
- When you disconnect from an address that is not in the dialing directory (command line or quick connect), GoTerm
  asks for a name and offers to save it. Esc declines. Not asked again once the address is in the list.
- Copy / paste: Ctrl+V pastes (in addition to Alt+V, Shift+Ins and right/middle click); Ctrl+C copies when text is
  selected (otherwise it is sent to the host); Ctrl+Ins copies. Paste also works in every text field (Quick connect,
  entry editor, settings, search) with Ctrl+V / Shift+Ins; Ctrl+C / Ctrl+X copy / cut the field.

## 1.5.1 (2026-10-21)
- Fixed: text from the previous connection showed in the window shadows (right edge and bottom) of the dialing
  directory and other menus when not connected. Shadows now fall on the desktop backdrop there.

## 1.5.0 (2026-10-21)
- Dialing directory search: press `/`, Ctrl+F or F8 and type; the list filters as you type across name, address, notes,
  connection type, user and port (all words must match, case-insensitive). Up/Down move within the matches, Enter dials
  the selected one, Esc clears the search. Also works in goterm-cli.

## 1.4.0 (2026-10-21)
- Builds for four platforms: Windows 64-bit and 32-bit, Linux 64-bit and 32-bit. The 32-bit Windows build has the
  icon too. (The 32-bit Windows build could not be run here; it needs Windows 10 or newer.)
- New **goterm-cli** for Linux (64/32-bit): the full application - dialing directory, menus, themes, scrollback,
  ZMODEM/XMODEM/YMODEM, telnet/SSH/RLogin - drawn in a terminal with ANSI escape codes (24-bit or 256 colors),
  mouse and bracketed paste. `goterm-cli [-mode 80x25] [-256] [target]`; Alt+Z or Ctrl+] opens the online menu.
- build.sh builds all targets into dist/.

## 1.3.0 (2026-10-21)
- Scrollback viewer: Ctrl+PgUp / Shift+PgUp / mouse wheel enters it; a position bar and scrollbar show where you are.
  Keys while scrolled back: PgUp/PgDn, Up/Down, Home (oldest), End or Esc (back to live), `/` or Ctrl+F search,
  F3 older match, Shift+F3 newer match, F2 or Ctrl+S save to a text file (in the download folder).
- The screen is now pushed into scrollback before a full clear (ESC[2J), so menus and screens that the BBS
  clears are not lost. Identical repeated redraws are not duplicated. Can be turned off in Settings.
- Online menu gains Scrollback: view / search / save / clear.

## 1.2.0 (2026-10-21)
- New connection types: **SSH** and **RLogin** (in addition to Telnet and Raw). Directory entries gain
  User name and Password fields; the port switches to 22 / 513 when you change the type.
- SSH: password, keyboard-interactive and unencrypted `~/.ssh/id_ed25519|id_ecdsa|id_rsa` keys; if no password is
  stored you are prompted. Host keys are trusted on first use and saved to `%APPDATA%\GoTerm\known_hosts`; a changed
  key is refused. Terminal resizes are sent to the server.
- Quick connect accepts `ssh://user@host:port`, `rlogin://...` and `telnet://...`; syncterm.lst import maps SSH/RLogin.
- SSH support uses golang.org/x/crypto (BSD licence), vendored under `third_party/`.

## 1.1.0 (2026-10-21)
- File transfer aligned with SyncTERM's own source (sbbs3/zmodem.c, xmodem.c): ZRINIT no longer requests
  control-character escaping, hex headers end in CR LF like SyncTERM's, matching what Synchronet-based BBSes expect.
- New XMODEM, XMODEM-CRC, XMODEM-1K, YMODEM and YMODEM-G upload/download (Go port of xmodem.c). Alt+U / Alt+D
  now ask which protocol to use (ZMODEM is first in the list).
- Tests against real lrzsz (sb/sx/rb/rx) added for the new protocols.

## 1.0.1 (2026-10-21)
- ZMODEM: every transfer now writes a trace to `%APPDATA%\GoTerm\zmodem.log` (headers seen/sent, first bytes
  in each direction, result). A failed transfer's error box names the log file.
- ZMODEM: downloads also auto-start when the host sends a binary ZFILE header without a ZRQINIT first.
- Added stress tests (fragmented TCP delivery, several files, 2 MB file) against real `sz`.

## 1.0.0 (2026-10-21)
First numbered release.

- Native Windows window (Win32, no third-party modules); dialing directory.
- ANSI/ANSImation fidelity: CP437 fonts (8x16, 8x14, 8x8), 9-dot cells, blink, ICE colors,
  scroll regions, scrollback, 16 / 256 / truecolor SGR.
- Sixel graphics, ANSI music (CSI | / BananaCom / CSI M) and bell.
- ZMODEM upload and download (auto-detected, tested against lrzsz sz/rz over telnet).
- Telnet (IAC negotiation, NAWS, terminal type) and raw TCP connections.
- Copy/paste: mouse selection copies on release; Alt+V / Shift+Ins / right-click paste.
- Terminal palette defaults to the standard VGA colors (A8/54/FF); import from a console .reg file.
- Interface themes (17, including Black & White), separate from terminal colors; editable border
  characters; per-element colors with a 256-color picker; save your own themes.
- Delete in the dialing directory is immediate (no prompt).
- Program icon (terminal window).
- Saved settings from earlier builds that held a leaked theme palette are reset to the default.
