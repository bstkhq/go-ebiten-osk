import assert from "node:assert/strict";
import { chromium } from "playwright";
import { PNG } from "pngjs";

const url = process.argv[2] ?? "http://127.0.0.1:8000/go-ebiten-osk/";
const captures = process.env.DEMO_CAPTURES;
// CSS-pixel targets in the visible fields, locale control and rightmost keys.
const scenarios = [
  { name: "desktop-720p", width: 1280, height: 720, density: 1,
    email: [448, 137, 107, 72], number: [875, 137, 107, 72], locale: [1045, 21, 213, 59], submissions: [21, 220, 233, 28],
    p: [1216, 370], three: [1067, 370], next: [1216, 670] },
  { name: "desktop-1080p", width: 1920, height: 1080, density: 1,
    email: [672, 206, 160, 108], number: [1312, 206, 160, 108], locale: [1568, 32, 320, 88], submissions: [32, 330, 350, 42],
    p: [1824, 555], three: [1600, 555], next: [1824, 1005] },
  { name: "phone-portrait", width: 390, height: 844, density: 3, touch: true,
    email: [13, 312, 65, 44], number: [13, 378, 65, 44], locale: [247, 174, 130, 36], submissions: [13, 429, 142, 17],
    p: [371, 639], three: [325, 639], next: [371, 815] },
  { name: "phone-landscape", width: 844, height: 390, density: 3, touch: true,
    email: [293, 74, 58, 39], number: [574, 74, 58, 39], locale: [717, 12, 116, 32], submissions: [12, 119, 126, 15],
    p: [802, 200], three: [703, 200], next: [802, 363] },
];

const cdp = process.env.DEMO_CHROMIUM_CDP;
const browser = cdp
  ? await chromium.connectOverCDP(cdp)
  : await chromium.launch({ args: process.env.DEMO_CHROMIUM_ARGS?.split(" ") });

try {
  for (const scenario of scenarios) {
    await play(scenario);
    console.log(`${scenario.name}: canvas, Email and Number typing, rightmost keys, locale switch, and local submission passed`);
  }
} finally {
  await browser.close();
}

async function play({ name, width, height, density, touch, email, number, locale, submissions, p, three, next }) {
  const page = await browser.newPage({
    viewport: { width, height },
    deviceScaleFactor: density,
    isMobile: !!touch,
    hasTouch: !!touch,
  });
  try {
    const errors = [];
    page.on("pageerror", (error) => errors.push(error));
    const loaded = page.waitForResponse((response) =>
      response.url().startsWith(url) && /^demo-[a-f0-9]{16}\.wasm$/.test(response.url().slice(url.length)));
    await page.goto(url);
    assert.equal((await loaded).status(), 200);
    await expectCanvasSize(page, width, height, density);

    // Read pixels from the composited frame, including the WebGL canvas.
    const at = async (area) => PNG.sync.read(await page.screenshot({ clip: pixelRect(area), scale: "css" }));
    const tap = touch ? await touchInput(page) : (x, y) => page.mouse.click(x, y, { delay: 100 });
    const select = ([x, y, width, height]) => tap(x + width / 2, y + height / 2);
    // A quick 20 CSS-pixel slide inside the same key must still type just once at DPR 3.
    const slide = name === "phone-landscape" ? 20 : 0;
    const typed = await typeOnScreen(page, () => at(number), () => select(number), () => tap(...three, slide), "3");

    const originalLocale = await at(locale);
    await select(locale);
    await waitForFrame("the next locale", async () => !(await at(locale)).data.equals(originalLocale.data));
    assert.deepEqual((await at(number)).data, typed.data, "locale switch preserves active field and value");

    // Email switches to the full alphabetic keyboard, whose P key reaches the right edge.
    const emailValue = await typeOnScreen(page, () => at(email), () => select(email), () => tap(...p), "p");

    await tap(...next);
    await waitForFrame("Next selects Number and preserves its value", async () => (await at(number)).data.equals(typed.data));
    const beforeSubmit = await at(submissions);
    await tap(three[0], next[1]); // Done is in the bottom-right cell on the number pad.
    await waitForFrame("the local submission counter after Done", async () => !(await at(submissions)).data.equals(beforeSubmit.data));
    assert.deepEqual((await at(number)).data, typed.data, "Done preserves the active Number field and value");
    await select(email);
    await waitForFrame("Email retains its value after Next", async () => (await at(email)).data.equals(emailValue.data));
    if (captures) await page.screenshot({ path: `${captures}/${name}.png` });

    if (touch) {
      const key = [width * 0.85, p[1]]; // The O key of the Spanish Email layout.
      const choice = [key[0], key[1] - (next[1] - p[1]) * 7 / 24];
      await typeAccent(page, at, email, emailValue, key, choice, name);
      console.log(`${name}: held a letter, saw the picker, and selected ó`);
    }

    if (name === "phone-portrait") {
      // Rotate the same page, then type in the field again without reloading.
      const landscape = scenarios.find(({ name }) => name === "phone-landscape");
      await page.setViewportSize({ width: landscape.width, height: landscape.height });
      await expectCanvasSize(page, landscape.width, landscape.height, density);
      const before = await expectFieldFill(() => at(landscape.email), "67,81,102");
      await tap(...landscape.p);
      const twice = await waitForFrame("a second letter after resize", async () => {
        const frame = await at(landscape.email);
        return !frame.data.equals(before.data) && frame;
      });
      await page.keyboard.press("Backspace", { delay: 100 });
      await waitForFrame("one character removed after resize", async () => (await at(landscape.email)).data.equals(before.data));
      await page.keyboard.press("p", { delay: 100 });
      await waitForFrame("the same character restored after resize", async () => (await at(landscape.email)).data.equals(twice.data));
    }
    assert.deepEqual(errors.map(String), []);
  } finally {
    await page.close();
  }
}

async function expectCanvasSize(page, width, height, density) {
  await page.waitForFunction(([w, h]) => {
    const canvas = document.querySelector("canvas");
    return canvas?.width === w && canvas?.height === h;
  }, [width * density, height * density]);
  const bounds = await page.locator("canvas").boundingBox();
  assert.deepEqual(bounds, { x: 0, y: 0, width, height });
}

function expectFieldFill(read, fill) {
  return waitForFrame(`the field with fill ${fill}`, async () => {
    const frame = await read();
    return [...frame.data.subarray(0, 3)].join() === fill && frame;
  });
}

async function typeOnScreen(page, read, select, tap, key) {
  await expectFieldFill(read, "49,54,64");
  await select();
  const focused = await expectFieldFill(read, "67,81,102");
  await tap();
  const typed = await waitForFrame(`the on-screen key ${key}`, async () => {
    const frame = await read();
    return !frame.data.equals(focused.data) && frame;
  });
  // Compare the visible text with the same character from the physical keyboard.
  await page.keyboard.press("Backspace", { delay: 100 });
  await waitForFrame("an empty field after Backspace", async () => (await read()).data.equals(focused.data));
  await page.keyboard.press(key, { delay: 100 });
  await waitForFrame(`the physical key ${key}`, async () => (await read()).data.equals(typed.data));
  return typed;
}

async function typeAccent(page, at, email, original, key, choice, name) {
  const session = await page.context().newCDPSession(page);
  const [x, y] = choice.map(Math.round);
  const popup = [x - 12, y - 10, 24, 20];
  const before = await at(popup);

  await touchEvent(session, "touchStart", key);
  await waitForFrame("the long-press picker", async () => !(await at(popup)).data.equals(before.data));
  assert.deepEqual((await at(email)).data, original.data, "holding a letter defers text entry");
  if (captures) await page.screenshot({ path: `${captures}/${name}-picker.png` });
  await touchEvent(session, "touchMove", choice);
  await page.waitForTimeout(100);
  await touchEvent(session, "touchEnd");

  const accented = await waitForFrame("the selected accented letter", async () => {
    const frame = await at(email);
    return !frame.data.equals(original.data) && frame;
  });
  const backspace = async () => {
    await page.keyboard.press("Backspace", { delay: 100 });
    await waitForFrame("the value before selecting an accent", async () => (await at(email)).data.equals(original.data));
  };
  await backspace();
  await session.send("Input.dispatchKeyEvent", { type: "keyDown", code: "KeyO", key: "ó", text: "ó" });
  await page.waitForTimeout(100);
  await session.send("Input.dispatchKeyEvent", { type: "keyUp", code: "KeyO", key: "ó" });
  await waitForFrame("the same ó from the physical keyboard", async () => (await at(email)).data.equals(accented.data));
  await backspace();
}

async function touchInput(page) {
  const session = await page.context().newCDPSession(page);
  return async (x, y, slide = 0) => {
    // A finger stays down across game ticks. Dispatch real browser touch events.
    await touchEvent(session, "touchStart", [x, y]);
    await page.waitForTimeout(100);
    if (slide) {
      await touchEvent(session, "touchMove", [x + slide, y]);
      await page.waitForTimeout(100);
    }
    await touchEvent(session, "touchEnd");
  };
}

function touchEvent(session, type, point) {
  const touchPoints = point ? [{ x: point[0], y: point[1] }] : [];
  return session.send("Input.dispatchTouchEvent", { type, touchPoints });
}

function pixelRect([x, y, width, height]) {
  return { x: x + 3, y: y + 3, width: width - 6, height: height - 6 };
}

async function waitForFrame(expected, read) {
  const deadline = Date.now() + 10000;
  do {
    const frame = await read();
    if (frame) return frame;
  } while (Date.now() < deadline);
  throw new Error(`Canvas did not draw ${expected}`);
}
