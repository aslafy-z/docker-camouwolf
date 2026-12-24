# docker-camouwolf

[Camouwolf](https://github.com/CamouBrowser/camouwolf), a Chromium that looks like an ordinary device, in a container:

- **Driven over the Chrome DevTools Protocol**, by Playwright, Puppeteer or anything else that speaks it. Nothing else is attached to the browser.
- **The same device at each start.** Its launcher draws one (screen, graphics card, fonts, time zone of the address it goes out by), which is kept beside the profile.
- **An optional screen in a web page**, with mouse, keyboard, paste, tabs and the DevTools. It works on a phone too.

```bash
docker run -d --name camouwolf --shm-size 1g -p 127.0.0.1:9222:9222 -p 127.0.0.1:6080:6080 -e SCREEN_ADDR=:6080 -v camouwolf:/data ghcr.io/aslafy-z/docker-camouwolf
```

Connect to it:

```js
const browser = await chromium.connectOverCDP("http://localhost:9222");
const page = await browser.contexts()[0].newPage();
```

Its screen is on <http://localhost:6080>.

> [!WARNING]
> Whoever reaches port 9222 controls the browser and its sessions, and it has no password. Keep it on `127.0.0.1` or in a private network.

## Settings

| Variable | Holds |
| --- | --- |
| `SCREEN_ADDR` | Where the screen listens, such as `:6080`. Without it, there is none |
| `SCREEN_KEY` | A secret to open the screen from another machine, as `http://address:6080/?key=…`. Without it, the screen only answers as `localhost` |
| `CAMOUWOLF_TELEMETRY` | `0` here: the launcher sends nothing to its authors. `1` turns that on |

Arguments of the container go to the browser: `docker run … ghcr.io/aslafy-z/docker-camouwolf --disable-gpu`.

`/data` holds the profile, and the device in `device.json`. Delete that file to draw another one. It is also drawn again when the version of the browser changes, because it has to match. The container runs as user 1000 and needs no privileges.

## Things to know

- The browser only answers to an IP address or `localhost`. From another container, connect to its IP address, or send `Host: localhost`.
- A page can tell that the DevTools are open, because they turn on the `Runtime` domain. The rest of the screen does not. Most automation libraries turn it on as well.
- A stop keeps the session. A crash loses the cookies of the last 30 seconds.
- Only the Linux device is supported: the fonts of the macOS and Windows ones are left out, along with a few of Adobe, because they are not free to share.

## Tags

| Tag | Holds |
| --- | --- |
| `latest` | The last build |
| `158.0.8127.36-1` | A version of Camouwolf. The commit it was built from is tagged `v158.0.8127.36-1` |

A tag moves when the same version is built again, after an update of the base image or of this repository: pin the digest to stay on one build.

Images are for amd64. Renovate opens a pull request for each new version, and merges it once the image it gives passes its test. The merge publishes the image.

## Development

```bash
docker build -t camouwolf . && ./test/run.sh camouwolf
```

The test needs Node.js and Chrome.
