// RGB cycle for the accent colour, like the ev4 colour picker's cycle box.
// While it runs, the accent is previewed through one small style element each
// frame; the real accent (backend + overlay) is only written when it stops,
// so the app does not hit the backend sixty times a second.
import { get, writable } from "svelte/store";
import { buildAccentOverlayCss, normalizeHexColor } from "./color";
import { currentThemeCustomAccentColor, currentThemeAccentKey } from "./stores";
import { setUserThemeAccentCustom } from "./persistence";

const STORAGE_KEY = "umb:rgbCycle";
const LIVE_STYLE_ID = "umb-accent-live";
const BASE_DEG_PER_SEC = 40;

export type Hsv = { h: number; s: number; v: number };

export function hexToHsv(hex: string): Hsv {
  const n = normalizeHexColor(hex) ?? "#860f22";
  const r = parseInt(n.slice(1, 3), 16) / 255;
  const g = parseInt(n.slice(3, 5), 16) / 255;
  const b = parseInt(n.slice(5, 7), 16) / 255;
  const max = Math.max(r, g, b);
  const d = max - Math.min(r, g, b);
  let h = 0;
  if (d > 0) {
    if (max === r) h = ((g - b) / d) % 6;
    else if (max === g) h = (b - r) / d + 2;
    else h = (r - g) / d + 4;
    h *= 60;
    if (h < 0) h += 360;
  }
  return { h, s: max === 0 ? 0 : d / max, v: max };
}

export function hsvToHex({ h, s, v }: Hsv): string {
  const c = v * s;
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1));
  const m = v - c;
  const [r, g, b] =
    h < 60 ? [c, x, 0] : h < 120 ? [x, c, 0] : h < 180 ? [0, c, x] :
    h < 240 ? [0, x, c] : h < 300 ? [x, 0, c] : [c, 0, x];
  const to = (n: number) => Math.round((n + m) * 255).toString(16).padStart(2, "0");
  return `#${to(r)}${to(g)}${to(b)}`;
}

type Saved = { on: boolean; speed: number };

function load(): Saved {
  try {
    const raw = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "null");
    if (raw && typeof raw === "object") {
      return { on: !!raw.on, speed: clampSpeed(Number(raw.speed) || 1) };
    }
  } catch {
    /* ignore */
  }
  return { on: false, speed: 1 };
}

function save(): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ on: get(rgbCycleOn), speed: get(rgbCycleSpeed) }));
  } catch {
    /* ignore */
  }
}

export function clampSpeed(n: number): number {
  return Math.min(5, Math.max(0.05, n));
}

const initial = load();
export const rgbCycleOn = writable(initial.on);
export const rgbCycleSpeed = writable(initial.speed);
/** The colour currently shown, whether previewed or committed. */
export const liveAccent = writable<string>("");

let frame = 0;
let last = 0;
let hsv: Hsv = { h: 0, s: 0.89, v: 0.53 };

/** Show a colour right away without saving it (dragging, cycling). */
export function previewAccent(hex: string): void {
  if (typeof document === "undefined") return;
  let el = document.getElementById(LIVE_STYLE_ID) as HTMLStyleElement | null;
  if (!el) {
    el = document.createElement("style");
    el.id = LIVE_STYLE_ID;
  }
  // Stay last in <head> so the preview wins over the saved accent overlay.
  if (el.parentNode !== document.head || el.nextSibling) document.head.appendChild(el);
  el.textContent = buildAccentOverlayCss(hex);
  liveAccent.set(hex);
}

function dropPreview(): void {
  document.getElementById(LIVE_STYLE_ID)?.remove();
}

/** Save a colour as the custom accent and drop the preview. */
export async function commitAccent(hex: string): Promise<void> {
  await setUserThemeAccentCustom(hex);
  dropPreview();
  liveAccent.set(hex);
}

function tickCycle(now: number): void {
  const dt = last ? Math.min(0.1, (now - last) / 1000) : 0;
  last = now;
  hsv = { ...hsv, h: (hsv.h + BASE_DEG_PER_SEC * get(rgbCycleSpeed) * dt) % 360 };
  previewAccent(hsvToHex(hsv));
  frame = requestAnimationFrame(tickCycle);
}

function startLoop(): void {
  if (frame) return;
  const from = get(liveAccent) || get(currentThemeCustomAccentColor) || "#860f22";
  hsv = hexToHsv(from);
  // A grey accent would cycle through nothing.
  if (hsv.s < 0.35) hsv.s = 0.85;
  if (hsv.v < 0.35) hsv.v = 0.6;
  last = 0;
  frame = requestAnimationFrame(tickCycle);
}

function stopLoop(): void {
  if (!frame) return;
  cancelAnimationFrame(frame);
  frame = 0;
  void commitAccent(hsvToHex(hsv));
}

export function setRgbCycle(on: boolean): void {
  rgbCycleOn.set(on);
  save();
  if (on) startLoop();
  else stopLoop();
}

export function setRgbCycleSpeed(speed: number): void {
  rgbCycleSpeed.set(clampSpeed(speed));
  save();
}

/** Call once after initTheme(): picks the cycle back up if it was left on. */
export function resumeRgbCycle(): void {
  if (get(rgbCycleOn)) startLoop();
}

/** Picking a preset or another theme stops the cycle. */
currentThemeAccentKey.subscribe((key) => {
  if (frame && key && key !== "custom") {
    cancelAnimationFrame(frame);
    frame = 0;
    rgbCycleOn.set(false);
    save();
    dropPreview();
  }
});
