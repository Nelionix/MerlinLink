"""Linux install smoke test. Optionally set BUSYBOX to a minimal ash multicall binary."""
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BB = Path(os.environ["BUSYBOX"]).resolve() if "BUSYBOX" in os.environ else None


def smoke(tmp):
    tools = tmp / "tools"
    jffs = tmp / "jffs"
    hook = jffs / "scripts/services-start"
    ctl = jffs / "scripts/merlin-link"
    css = tmp / "index_style.css"
    for folder in (tools, hook.parent, tmp / "scripts", tmp / "bin"):
        folder.mkdir(parents=True)
    (tmp / "uid").write_text("Uid:\t0\t0\t0\t0\n")
    css.write_text("/* stock */")
    original = "#!/bin/sh\necho existing-hook\nexit 0\n"
    hook.write_text(original)
    hook.chmod(0o700)

    # No id, stat, sha256sum or inherited system PATH. Mock mounts with hard links.
    for name in "sh [ echo printf dirname awk grep sed du df cat chmod cp head kill mkdir mv readlink rm sleep tail touch".split():
        (tools / name).symlink_to(BB or shutil.which(name))

    def stub(name, body):
        path = tools / name
        path.write_text("#!/bin/sh\n" + body + "\n")
        path.chmod(0o700)

    stub("mount", 'mv "$4" "$4.orig" && /bin/ln "$3" "$4"')
    stub("umount", 'mv "$1.orig" "$1"')
    stub("uname", "echo aarch64")
    stub("service", "exit 1")
    stub("wl", "echo 1")
    stub("nvram", """case "$2" in
      jffs2_scripts) echo 1;;
      productid) echo RT-AX88U;;
      lan_ipaddr) echo 192.168.50.1;;
      firmver) echo 3.0.0.4;;
      buildno) echo 388;;
      extendno) echo 10_2;;
      wl0_ifname) echo eth6;;
      wl1_ifname) echo eth7;;
      wl0_hwaddr) echo 02:11:22:33:44:55;;
      wl1_hwaddr) echo 02:11:22:33:44:56;;
    esac""")

    for name in ("install.sh", "scripts/merlin-link"):
        script = (ROOT / name).read_text()
        script = script.replace("#!/bin/sh", f"#!{tools}/sh")
        script = script.replace("PATH=/sbin:/bin:/usr/sbin:/usr/bin", f"PATH={tools}")
        script = script.replace("/proc/$$/status", str(tmp / "uid"))
        script = script.replace("/jffs", str(jffs)).replace("/www/index_style.css", str(css))
        script = script.replace("/var/run/merlin-link", str(tmp / "run"))
        script = script.replace('set -- -dir', 'set -- -port 0 -dir')
        assert "PATH=/sbin" not in script
        (tmp / name).write_text(script)
    # Use the host build with an ephemeral loopback port and simulated ASUS commands.
    binary = tmp / "bin/merlin-link-arm64"
    subprocess.run(["go", "build", "-o", binary, "."], cwd=ROOT, check=True)
    skin = tmp / "scripts/skin.css"
    shutil.copyfile(ROOT / "scripts/skin.css", skin)
    files = ("bin/merlin-link-arm64", "scripts/merlin-link", "scripts/skin.css", "install.sh")
    manifest = "".join(f"{hashlib.sha256((tmp / f).read_bytes()).hexdigest()}  {f}\n" for f in files)
    sums = tmp / "SHA256SUMS"
    sums.write_text(manifest)

    def run(*args, error=None):
        p = subprocess.run(args, cwd=tmp, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                           text=True, timeout=30)
        if error:
            assert p.returncode and error in p.stdout, p.stdout
            assert not ctl.exists() and hook.read_text() == original
        else:
            assert p.returncode == 0, p.stdout
        return p.stdout

    install = (tools / "sh", "install.sh")
    try:
        nvram = tools / "nvram"
        nvram.chmod(0o600)
        run(*install, error="Missing executable: nvram")
        nvram.chmod(0o700)
        run(*install, error="Cannot verify package")
        (tools / "openssl").symlink_to(shutil.which("openssl"))
        sums.write_text("")
        run(*install, error="Missing checksum")
        sums.write_text(manifest)
        skin.write_text("corrupted")
        run(*install, error="Checksum error: scripts/skin.css")
        shutil.copyfile(ROOT / "scripts/skin.css", skin)
        assert "Running" in run(*install)
        assert "Skin on" in run(ctl, "status")
        (tools / "openssl").unlink()
        (tools / "sha256sum").symlink_to(shutil.which("sha256sum"))
        assert "Running" in run(*install)
        assert hook.read_text().count("# merlin-link") == 1
        run(ctl, "uninstall")
        assert not ctl.exists() and hook.read_text() == original
        assert css.read_text() == "/* stock */"
    finally:
        if ctl.exists():
            run(ctl, "stop")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory() as directory:
        smoke(Path(directory))
    print("OK: utility checks, SHA-256, install, upgrade, status, uninstall")
