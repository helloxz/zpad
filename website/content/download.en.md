---
title: "Download"
heading: "Download ZPad"
layout: download
lead: "Available for macOS, Windows and Linux. Pick the right package; install and update notes are below."
macos_title: "macOS 12 or later"
windows_title: "Windows 10 / 11 (64-bit)"
linux_title: "Linux"
notes_title: "Install notes"
notes:
  - title: "Windows 10 / 11 (64-bit)"
    items:
      - text: "On Windows, SmartScreen warns about an unknown publisher: More info → Run anyway."
      - text: "The Windows portable zip keeps settings, session and drafts in a zpad-data folder beside ZPad.exe: move the whole folder to take them along, delete it to leave nothing behind."
  - title: "macOS 12 or later"
    items:
      - text: "On macOS, Gatekeeper blocks the first launch: right-click the app and choose Open, or allow it under System Settings → Privacy & Security."
      - text: "If it still says the app is damaged or cannot be verified, the installer is not signed by Apple, so remove the quarantine flag by hand. Installing in /Applications usually needs sudo."
        code: "sudo xattr -dr com.apple.quarantine /Applications/ZPad.app"
  - title: "Linux"
    items:
      - text: "On Linux the deb and rpm install into /opt and update through the package manager, not the app itself. From the download folder, install in a terminal:"
        linux_install: true
      - text: "Do not hand the deb to Software by double-clicking it: on Debian and others the details page stays put with no install button and no error, so the command above is the reliable way. To remove it, run sudo apt remove zpad (sudo dnf remove zpad for the rpm)."
      - text: "On Arch Linux, download PKGBUILD, zpad-*-linux-amd64.tar.gz, zpad-256x256.png and zpad-512x512.png from the release into one folder, then run (pacman manages it; it does not update itself):"
        code: "makepkg -si"
      - text: "Other distributions can use the tar.gz from the release; to get in-app updates, install with install.sh into ~/.local:"
        code: "curl -fsSL https://github.com/helloxz/zpad/releases/latest/download/install.sh | sh"
  - title: "Updates"
    items:
      - text: "The updater needs the app in a writable folder (such as ~/Applications on macOS); an app run from the read-only DMG, or installed machine-wide in Program Files, will not update."
license_note: "ZPad is open source under AGPL-3.0; the source and every release live on GitHub."
---
