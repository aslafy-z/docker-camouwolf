"""Starts camouwolf as one device, the same at each start.

The launcher of camouwolf draws a device (screen, graphics card, fonts, time
zone of the address it goes out by). It is kept beside the profile, so that an
account is always seen from the same one, and drawn again when the version of the
browser changes, because it has to match.
"""

import glob
import json
import os
import subprocess
import sys

DATA = "/data"
PROFILE = f"{DATA}/profile"
DEVICE = f"{DATA}/device.json"
BROWSER = os.environ["CAMOUWOLF_EXECUTABLE_PATH"]


def draw(profile):
    from camouwolf.addons import DefaultAddons
    from camouwolf.utils import launch_options

    options = launch_options(
        os="linux",
        geoip=True,
        headless=False,
        persistent_context=True,
        user_data_dir=profile,
        exclude_addons=[DefaultAddons.UBO],
        telemetry=False,
    )
    env = {k: str(v) for k, v in options["env"].items() if os.environ.get(k) != str(v)}
    with open(env.pop("FONTCONFIG_FILE")) as f:
        return {"args": options["args"], "env": env, "fonts": f.read()}


def device():
    with open(os.path.join(os.path.dirname(BROWSER), "version.json")) as f:
        version = json.load(f)["version"]
    try:
        with open(DEVICE) as f:
            kept = json.load(f)
        if kept["version"] == version:
            return kept
    except FileNotFoundError:
        pass
    drawn = {"version": version, **draw(PROFILE)}
    with open(DEVICE + ".new", "w") as f:
        json.dump(drawn, f)
    os.replace(DEVICE + ".new", DEVICE)
    return drawn


def main():
    # Left by a stop that was not clean. Nothing else uses this profile.
    for lock in glob.glob(f"{PROFILE}/Singleton*") + glob.glob("/tmp/.X*-lock"):
        os.remove(lock)
    os.environ["DISPLAY"] = ":7"
    screen = subprocess.Popen(["Xvfb", ":7", "-screen", "0", "1920x1080x24", "-nolisten", "tcp"], stderr=subprocess.DEVNULL)
    if "--fetch" in sys.argv:
        draw("/tmp/fetch")
        screen.terminate()
        return
    d = device()
    with open("/tmp/fonts.conf", "w") as f:
        f.write(d["fonts"])
    # The browser only listens on loopback.
    subprocess.Popen(["socat", "TCP-LISTEN:9222,fork,reuseaddr", "TCP:127.0.0.1:9223"], stderr=subprocess.DEVNULL)
    if os.environ.get("SCREEN_ADDR"):
        subprocess.Popen(["screen", "127.0.0.1:9223"])
    args = [
        BROWSER,
        *d["args"],
        "--no-sandbox",  # It would need privileges that the container lacks.
        "--password-store=basic",
        f"--user-data-dir={PROFILE}",
        "--remote-debugging-port=9223",
        *sys.argv[1:],
        "about:blank",
    ]
    os.execve(BROWSER, args, {**os.environ, **d["env"], "FONTCONFIG_FILE": "/tmp/fonts.conf"})


main()
