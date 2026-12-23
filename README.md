<div align="center">
  <img src="ui/logo.svg" width="72" alt="">
  <h1>Merlin Link</h1>
  <p><strong>English</strong> · <a href="README.ru.md">Русский</a></p>
  <p><strong>Bring your ASUS router into UniFi Network</strong></p>
  <p>
    <a href="https://github.com/Nelionix/MerlinLink/releases/tag/v0.1.0"><img alt="v0.1.0" src="https://img.shields.io/badge/release-v0.1.0-087ff5"></a>
    <a href="LICENSE"><img alt="GPL-3.0-or-later" src="https://img.shields.io/badge/license-GPL--3.0--or--later-17855a"></a>
    <img alt="ARMv7 and ARM64" src="https://img.shields.io/badge/Linux-ARMv7%20%7C%20ARM64-34435a">
    <img alt="Русский, English, Deutsch" src="https://img.shields.io/badge/WebUI-RU%20%C2%B7%20EN%20%C2%B7%20DE-087ff5">
  </p>
  <p><a href="https://github.com/Nelionix/MerlinLink/releases/download/v0.1.0/merlin-link-router.tar.gz"><strong>Download installer</strong></a> · <a href="#installation">Installation</a> · <a href="#try-the-dashboard">Try the dashboard</a></p>
</div>

Merlin Link runs on your ASUS router and presents it to UniFi Network as a **U6 Pro** access point. Monitor wireless clients in UniFi while ASUS continues to handle routing, firewall rules and the built-in administration panel.

![Merlin Link dashboard with sample data](docs/en-overview.png)

## What you can do

- **In UniFi Network**, adopt each router separately, monitor its connection and use Locate to identify it in Merlin Link.
- **In the local dashboard**, inspect both radios and connected clients. Review a Wi-Fi profile from UniFi before applying it to ASUS. Configuration writes are off by default.
- **On firmware branch 388**, set up a timed guest network or a dedicated 2.4 GHz IoT network using ASUS guest slots. These profiles cover selected features inspired by 3006. Automatic VLANs and the full Guest Network Pro suite are outside their scope.

| Wireless clients | Network profiles |
|:---:|:---:|
| [![Clients](docs/en-clients.png)](docs/en-clients.png) | [![Networks](docs/en-networks.png)](docs/en-networks.png) |

## Compatibility

| Router | Firmware |
|---|---|
| ASUS RT-AX88U (original, non-Pro) | [Asuswrt-Merlin](https://www.asuswrt-merlin.net/) 3004.388 |
| ASUS TUF Gaming AX5400 | [Asuswrt-Merlin by GNUton](https://gnuton.asuswrt-merlin.net/) · [3004.388.11_1-gnuton1](https://github.com/Asuswrt-Merlin/asuswrt-merlin.ng-3004.gnuton/releases/tag/3004.388.11_1-gnuton1) for TUF-AX5400 |

> [!IMPORTANT]
> Experimental release. Two simulated ASUS devices successfully joined UniFi Network 10.0.162 in the lab. Physical routers remain untested. Back up your settings and JFFS before installation. Verify guest isolation and timer expiry on your own hardware before relying on them.

## Try the dashboard

With Go 1.23 or later, run the demo on your computer. It uses sample data and requires no router or controller.

```sh
git clone https://github.com/Nelionix/MerlinLink.git
cd MerlinLink
go run . -demo
```

Open [127.0.0.1:8787](http://127.0.0.1:8787/). The demo starts with the RT-AX88U. Press Ctrl+C and run `go run . -demo -demo-model TUF-AX5400` to see the other model.

## Installation

1. Connect over Ethernet. Enable JFFS custom scripts, LAN-only SSH and SSH port forwarding on your router. Allow at least 8 MiB of free JFFS storage and 30 MiB of free RAM.
2. Download **merlin-link-router.tar.gz** and **SHA256SUMS** from the [release](https://github.com/Nelionix/MerlinLink/releases/tag/v0.1.0). The package installs over SSH. Never upload it to the firmware update page.
3. On your computer, verify the archive and open a tunnel. Replace the username and address below with your own.

```sh
sha256sum -c SHA256SUMS &&
scp -O merlin-link-router.tar.gz admin@192.168.50.1:/tmp/ &&
ssh -L 127.0.0.1:8787:127.0.0.1:8787 admin@192.168.50.1
```

4. In the router SSH session, run the following commands. The installer selects ARMv7 or ARM64 and adds a startup entry to `/jffs/scripts/services-start`.

```sh
cd /tmp &&
mkdir -m 700 merlin-link-setup &&
cd merlin-link-setup &&
tar -xzf /tmp/merlin-link-router.tar.gz &&
cd merlin-link &&
sh install.sh &&
cat /jffs/addons/merlin-link/state/ui.key
```

5. Keep SSH open. Sign in at [127.0.0.1:8787](http://127.0.0.1:8787/) with the displayed key. Keep it private.
6. In **Controller**, enter your local inform URL, for example `http://192.168.50.10:8080/inform`. Connect, match the virtual MAC address in UniFi Devices and select **Adopt**. Disable automatic firmware updates for the emulated AP. Check telemetry before enabling any writes.

## Build from source

```sh
go test ./...
go vet ./...
sh build.sh
```

The installer archive is written to `dist/merlin-link-router.tar.gz`. See the [detailed guide in Russian](docs/guide.ru.md) for profile settings, diagnostics and rollback.

## License

Copyright © Nik (Nelionix). You may redistribute and modify Merlin Link under the [GNU GPL version 3](LICENSE) or any later version at your option (`GPL-3.0-or-later`). Provided without warranty. Binaries include [Go code](GO-LICENSE).

Product photos © ASUS. [RT-AX88U](https://dlcdnwebimgs.asus.com/gain/a89e4c03-5c2f-4393-a66b-274500da184f/w600) · [TUF Gaming AX5400](https://dlcdnwebimgs.asus.com/gain/2f77c780-f669-4351-b5de-f5521ba5b3b1/w600). Images and trademarks belong to their respective owners. This independent project is unaffiliated with ASUS and Ubiquiti.
