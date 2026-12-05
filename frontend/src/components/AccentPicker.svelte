<script lang="ts">
  // The ev4 colour picker: saturation/value box, hue strip and an RGB cycle
  // box. While cycling, the box turns into a rainbow and the hue strip into a
  // speed slider. Changes preview live and are saved when you let go.
  import { onDestroy } from "svelte";
  import { t } from "../stores/i18n";
  import { dropdownDismiss } from "../lib/actions/dropdownDismiss";
  import {
    commitAccent,
    hexToHsv,
    hsvToHex,
    liveAccent,
    previewAccent,
    rgbCycleOn,
    rgbCycleSpeed,
    setRgbCycle,
    setRgbCycleSpeed,
    type Hsv,
  } from "../lib/theme/rgbCycle";

  export let color = "#860f22";

  const MIN = 0.05;
  const MAX = 5;

  let open = false;
  let hsv: Hsv = hexToHsv(color);
  let dragging: "sv" | "hue" | null = null;
  let svEl: HTMLDivElement | null = null;
  let hueEl: HTMLDivElement | null = null;

  // Follow outside changes (presets, cycle) unless the user is dragging.
  $: if (!dragging) hsv = hexToHsv($liveAccent && $rgbCycleOn ? $liveAccent : color);
  $: shown = $rgbCycleOn && $liveAccent ? $liveAccent : hsvToHex(hsv);
  $: hueHex = hsvToHex({ h: hsv.h, s: 1, v: 1 });
  // Speed slider is quadratic so slow speeds get most of the strip.
  $: speedPos = Math.sqrt(($rgbCycleSpeed - MIN) / (MAX - MIN));

  function rel(el: HTMLElement, e: PointerEvent): { x: number; y: number } {
    const r = el.getBoundingClientRect();
    return {
      x: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)),
      y: Math.min(1, Math.max(0, (e.clientY - r.top) / r.height)),
    };
  }

  function apply(e: PointerEvent): void {
    if (dragging === "sv" && svEl && !$rgbCycleOn) {
      const p = rel(svEl, e);
      hsv = { ...hsv, s: p.x, v: 1 - p.y };
      previewAccent(hsvToHex(hsv));
    } else if (dragging === "hue" && hueEl) {
      const p = rel(hueEl, e);
      if ($rgbCycleOn) {
        setRgbCycleSpeed(MIN + (MAX - MIN) * p.y * p.y);
      } else {
        hsv = { ...hsv, h: Math.min(359.9, p.y * 360) };
        previewAccent(hsvToHex(hsv));
      }
    }
  }

  function down(kind: "sv" | "hue", e: PointerEvent): void {
    if (kind === "sv" && $rgbCycleOn) return;
    dragging = kind;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    apply(e);
  }

  function up(): void {
    if (!dragging) return;
    const wasColour = !$rgbCycleOn;
    dragging = null;
    if (wasColour) void commitAccent(hsvToHex(hsv));
  }

  function keyNudge(kind: "sv" | "hue", e: KeyboardEvent): void {
    const step = e.shiftKey ? 0.1 : 0.02;
    let changed = true;
    if (kind === "hue") {
      if ($rgbCycleOn) {
        const d = e.key === "ArrowUp" ? -step : e.key === "ArrowDown" ? step : 0;
        if (!d) return;
        const p = Math.min(1, Math.max(0, speedPos + d));
        setRgbCycleSpeed(MIN + (MAX - MIN) * p * p);
        e.preventDefault();
        return;
      }
      if (e.key === "ArrowUp") hsv = { ...hsv, h: Math.max(0, hsv.h - step * 360) };
      else if (e.key === "ArrowDown") hsv = { ...hsv, h: Math.min(359.9, hsv.h + step * 360) };
      else changed = false;
    } else {
      if (e.key === "ArrowLeft") hsv = { ...hsv, s: Math.max(0, hsv.s - step) };
      else if (e.key === "ArrowRight") hsv = { ...hsv, s: Math.min(1, hsv.s + step) };
      else if (e.key === "ArrowUp") hsv = { ...hsv, v: Math.min(1, hsv.v + step) };
      else if (e.key === "ArrowDown") hsv = { ...hsv, v: Math.max(0, hsv.v - step) };
      else changed = false;
    }
    if (changed) {
      e.preventDefault();
      void commitAccent(hsvToHex(hsv));
    }
  }

  onDestroy(() => {
    if (dragging && !$rgbCycleOn) void commitAccent(hsvToHex(hsv));
  });
</script>

<div class="umb-picker" use:dropdownDismiss={open} on:dismiss={() => (open = false)}>
  <button
    type="button"
    class="umb-picker__swatch"
    style={`--c:${shown}`}
    aria-label={$t("Settings_AccentColor_CustomPicker")}
    aria-expanded={open}
    on:click={() => (open = !open)}
  ></button>

  {#if open}
    <div class="umb-picker__pop" role="dialog" aria-label={$t("Settings_AccentColor_CustomPicker")}>
      <div class="umb-picker__row">
        <div
          bind:this={svEl}
          class="umb-picker__sv"
          class:is-cycle={$rgbCycleOn}
          style={`--hue:${hueHex}`}
          role="slider"
          tabindex="0"
          aria-label="Saturation and brightness"
          aria-valuetext={shown}
          aria-valuenow={Math.round(hsv.s * 100)}
          aria-disabled={$rgbCycleOn}
          on:pointerdown={(e) => down("sv", e)}
          on:pointermove={apply}
          on:pointerup={up}
          on:pointercancel={up}
          on:keydown={(e) => keyNudge("sv", e)}
        >
          {#if $rgbCycleOn}
            <span class="umb-picker__cycle-label">RGB CYCLE</span>
          {:else}
            <span class="umb-picker__sv-dot" style={`left:${hsv.s * 100}%;top:${(1 - hsv.v) * 100}%`}></span>
          {/if}
        </div>
        <div
          bind:this={hueEl}
          class="umb-picker__hue"
          class:is-speed={$rgbCycleOn}
          role="slider"
          tabindex="0"
          aria-label={$rgbCycleOn ? "Cycle speed" : "Hue"}
          aria-valuemin={$rgbCycleOn ? MIN : 0}
          aria-valuemax={$rgbCycleOn ? MAX : 360}
          aria-valuenow={$rgbCycleOn ? Math.round($rgbCycleSpeed * 100) / 100 : Math.round(hsv.h)}
          on:pointerdown={(e) => down("hue", e)}
          on:pointermove={apply}
          on:pointerup={up}
          on:pointercancel={up}
          on:keydown={(e) => keyNudge("hue", e)}
        >
          <span class="umb-picker__hue-mark" style={`top:${($rgbCycleOn ? speedPos : hsv.h / 360) * 100}%`}></span>
        </div>
      </div>
      <div class="umb-picker__foot">
        <span class="umb-picker__hex">{shown.toUpperCase()}</span>
        <label class="umb-picker__cycle">
          <span>RGB cycle</span>
          <input
            type="checkbox"
            checked={$rgbCycleOn}
            on:change={(e) => setRgbCycle(e.currentTarget.checked)}
          />
        </label>
      </div>
    </div>
  {/if}
</div>

<style lang="scss">
  .umb-picker {
    position: relative;
    display: inline-flex;
  }
  .umb-picker__swatch {
    width: 28px;
    height: 14px;
    min-height: 0;
    padding: 0;
    border: 1px solid #202020;
    border-radius: 0;
    background: var(--c);
    box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.6);
    cursor: pointer;
  }
  .umb-picker__swatch:hover,
  .umb-picker__swatch[aria-expanded="true"] {
    border-color: #3a3a3a;
  }
  .umb-picker__pop {
    position: absolute;
    z-index: 60;
    top: calc(100% + 3px);
    right: 0;
    padding: 8px;
    background: #090909;
    border: 1px solid #202020;
    box-shadow: 0 0 0 1px #000, 0 8px 24px rgba(0, 0, 0, 0.6);
  }
  .umb-picker__row {
    display: flex;
    gap: 8px;
  }
  .umb-picker__sv {
    position: relative;
    width: 224px;
    height: 168px;
    background:
      linear-gradient(to top, #000, transparent),
      linear-gradient(to right, #fff, var(--hue));
    cursor: crosshair;
    touch-action: none;
    outline: none;
    border: 1px solid #000;
  }
  .umb-picker__sv.is-cycle {
    cursor: default;
    background:
      linear-gradient(to top, rgba(0, 0, 0, 0.55), rgba(0, 0, 0, 0.15)),
      linear-gradient(to right, #f00, #ff0, #0f0, #0ff, #00f, #f0f, #f00);
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .umb-picker__cycle-label {
    font-weight: 700;
    font-size: 12px;
    letter-spacing: 0.08em;
    color: #fff;
    text-shadow: 0 1px 2px #000;
  }
  .umb-picker__sv-dot {
    position: absolute;
    width: 6px;
    height: 6px;
    margin: -4px 0 0 -4px;
    border: 1px solid #fff;
    box-shadow: 0 0 0 1px #000;
    pointer-events: none;
  }
  .umb-picker__hue {
    position: relative;
    width: 16px;
    height: 168px;
    border: 1px solid #000;
    background: linear-gradient(to bottom, #f00, #ff0, #0f0, #0ff, #00f, #f0f, #f00);
    cursor: ns-resize;
    touch-action: none;
    outline: none;
  }
  .umb-picker__hue.is-speed {
    background: linear-gradient(to bottom, #1a1a1a, var(--accent, #860f22));
  }
  .umb-picker__hue-mark {
    position: absolute;
    left: -2px;
    right: -2px;
    height: 3px;
    margin-top: -2px;
    background: #fff;
    box-shadow: 0 0 0 1px #000;
    pointer-events: none;
  }
  .umb-picker__sv:focus-visible,
  .umb-picker__hue:focus-visible {
    box-shadow: 0 0 0 1px var(--accent, #860f22);
  }
  .umb-picker__foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 8px;
    font-size: 11px;
    color: #808080;
  }
  .umb-picker__hex {
    font-family: ui-monospace, Consolas, monospace;
  }
  .umb-picker__cycle {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
  }
  .umb-picker__cycle input {
    width: 11px;
    height: 11px;
    margin: 0;
  }
  @media (prefers-reduced-motion: reduce) {
    .umb-picker__sv.is-cycle {
      background: #1a1a1a;
    }
  }
</style>
