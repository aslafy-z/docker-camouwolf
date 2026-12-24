// Uses the page of the screen in a headless Chrome, as a person does.
import {spawn} from "node:child_process";
import {mkdtempSync, rmSync, writeFileSync} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";

const [browser, screen, url] = process.argv.slice(2);
const wait = (ms) => new Promise((done) => setTimeout(done, ms));
async function attach(address) {
  const socket = new WebSocket(address), answers = new Map();
  await new Promise((done, failed) => { socket.onopen = done; socket.onerror = failed; });
  let last = 0;
  socket.onmessage = ({data}) => { const m = JSON.parse(data); answers.get(m.id)?.(m); };
  const send = (method, params) => new Promise((done) => { answers.set(++last, done); socket.send(JSON.stringify({id: last, method, params})); });
  const run = async (expression) => {
    const {result, error} = await send("Runtime.evaluate", {expression, awaitPromise: true, returnByValue: true});
    if (error || result.exceptionDetails) throw new Error(JSON.stringify(error ?? result.exceptionDetails));
    return result.result.value;
  };
  return {send, run};
}
async function until(what, check) {
  let got;
  for (let i = 0; i < 80; i++) { got = await check().catch((e) => String(e)); if (got === true) return; await wait(250); }
  throw new Error(`${what}: ${JSON.stringify(got)}`);
}

const profile = mkdtempSync(join(tmpdir(), "screen-"));
const chrome = spawn(browser, ["--headless=new", "--password-store=basic", "--no-first-run", "--remote-debugging-port=0", `--user-data-dir=${profile}`, "--window-size=1300,1100", "about:blank"], {stdio: ["ignore", "ignore", "pipe"]});
try {
  const port = await new Promise((done) => { let said = ""; chrome.stderr.on("data", (d) => { const m = (said += d).match(/127\.0\.0\.1:(\d+)/); if (m) done(m[1]); }); });
  const pages = async (base) => (await (await fetch(`${base}/json/list`)).json()).filter((t) => t.type === "page");
  const viewer = await attach((await pages(`http://127.0.0.1:${port}`))[0].webSocketDebuggerUrl);
  await viewer.send("Page.navigate", {url: `${screen}/`});
  await until("the screen has a tab", () => viewer.run(`document.querySelectorAll("#tabs .name").length > 0`));

  // The address bar.
  await viewer.run(`document.querySelector("#go input").value = ${JSON.stringify(url)}; document.querySelector("#go").requestSubmit()`);
  let id;
  await until("the page opens", async () => { id = (await pages(screen)).find((t) => t.url === url)?.id; return !!id || "no tab is there"; });
  const seen = await attach(`${screen.replace("http", "ws")}/devtools/page/${id}`);
  await until("the picture comes", () => viewer.run(`(() => { const c = document.querySelector("canvas"); return c.width > 600 && c.getContext("2d").getImageData(c.width / 2, c.height - 20, 1, 1).data[0] > 200; })()`));
  if (process.env.SHOT) writeFileSync(process.env.SHOT, Buffer.from((await viewer.send("Page.captureScreenshot")).result.data, "base64"));

  // A click, then keys, paste and select all, then the wheel.
  const box = await viewer.run(`(() => { const b = document.querySelector("canvas").getBoundingClientRect(); return {x: b.x + b.width / 2, y: b.y + 40}; })()`);
  const mouse = (type, more) => viewer.send("Input.dispatchMouseEvent", {type, ...box, ...more});
  await mouse("mouseMoved");
  await mouse("mousePressed", {button: "left", buttons: 1, clickCount: 1});
  await mouse("mouseReleased", {button: "left", clickCount: 1});
  await until("a click arrives", () => seen.run("clicked === true && document.activeElement === field"));
  const key = async (key, code, windowsVirtualKeyCode, more) => {
    await viewer.send("Input.dispatchKeyEvent", {type: more?.text ? "keyDown" : "rawKeyDown", key, code, windowsVirtualKeyCode, ...more});
    await viewer.send("Input.dispatchKeyEvent", {type: "keyUp", key, code, windowsVirtualKeyCode, modifiers: more?.modifiers});
  };
  await key("x", "KeyX", 88, {text: "x"});
  await until("a key arrives", () => seen.run(`field.value === "x" || field.value`));
  await key("a", "KeyA", 65, {modifiers: 2});
  await viewer.run(`(() => { const d = new DataTransfer(); d.setData("text", "é@ 1z"); document.dispatchEvent(new ClipboardEvent("paste", {clipboardData: d})); })()`);
  await key("Backspace", "Backspace", 8);
  await until("select all, paste and backspace", () => seen.run(`field.value === "é@ 1" || field.value`));
  await mouse("mouseWheel", {deltaX: 0, deltaY: 300});
  await until("the wheel scrolls", () => seen.run("scrollY > 0 || scrollY"));

  // The DevTools of the browser, through the same guard.
  await viewer.send("Page.navigate", {url: `${screen}/devtools/inspector.html?ws=${screen.slice(7)}/devtools/page/${id}`});
  await until("the DevTools open", () => viewer.run(`(() => { const all = (r) => [...r.querySelectorAll("*")].flatMap((e) => [e, ...(e.shadowRoot ? all(e.shadowRoot) : [])]); return all(document).some((e) => e.textContent?.trim() === "Elements"); })()`));
  if (process.env.SHOT) writeFileSync(process.env.SHOT.replace(".", "-inspector."), Buffer.from((await viewer.send("Page.captureScreenshot")).result.data, "base64"));
} finally {
  const gone = new Promise((done) => chrome.once("exit", done));
  chrome.kill();
  await gone;
  await wait(200);
  rmSync(profile, {recursive: true, force: true});
}
process.exit();
