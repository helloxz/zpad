---
title: "下载"
heading: "下载 ZPad"
layout: download
lead: "支持 macOS、Windows 与 Linux，请根据自身操作系统下载，安装和更新方式见下方说明。"
macos_title: "macOS 12 及以上"
windows_title: "Windows 10 / 11（64 位）"
linux_title: "Linux"
notes_title: "安装说明"
notes:
  - title: "Windows 10 / 11（64 位）"
    items:
      - text: "Windows 会提示「未知发布者」：点「更多信息」→「仍要运行」。"
      - text: "Windows 便携版（zip）把设置、会话和草稿存在 ZPad.exe 同级的 zpad-data 文件夹：整个文件夹拷走即可带走，删掉文件夹即清理干净。"
  - title: "macOS 12 及以上"
    items:
      - text: "macOS 首次打开会被 Gatekeeper 拦下：右键应用 → 打开，或到「系统设置 → 隐私与安全性」里选「仍要打开」。"
      - text: "仍提示「已损坏」或「无法验证开发者」：安装包没有 Apple 开发者签名，需要手动去掉隔离属性。装在 /Applications 时一般要加 sudo。"
        code: "sudo xattr -dr com.apple.quarantine /Applications/ZPad.app"
  - title: "Linux"
    items:
      - text: "Linux 的 deb / rpm 装到 /opt，由包管理器更新，不参与应用内自更新。在下载目录里用终端安装："
        linux_install: true
      - text: "不要双击 deb 交给「软件」安装：Debian 等发行版会停在详情页、没有安装按钮也不报错，用上面的命令更可靠。卸载用 sudo apt remove zpad，rpm 为 sudo dnf remove zpad。"
      - text: "Arch Linux 使用 Releases 里的 PKGBUILD 安装：把 PKGBUILD、对应版本的 zpad-*-linux-amd64.tar.gz、zpad-256x256.png 和 zpad-512x512.png 下载到同一目录，然后运行（由 pacman 管理，不参与应用内更新）："
        code: "makepkg -si"
      - text: "其他发行版可以用 Releases 里的 tar.gz；想用应用内自更新，就用 install.sh 装到 ~/.local："
        code: "curl -fsSL https://github.com/helloxz/zpad/releases/latest/download/install.sh | sh"
  - title: "自更新"
    items:
      - text: "自动更新要求应用装在可写目录（例如 macOS 的 ~/Applications）；从只读 DMG 或 Windows 的 Program Files 机器级安装收不到更新。"
license_note: "ZPad 以 AGPL-3.0 开源，源码和每个版本都在 GitHub 上。"
---
