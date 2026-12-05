<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import { Window } from "@wailsio/runtime";

import { TimerService } from "../../bindings/github.com/andrewwphillips/timers-wails";
import type { Platform } from "../composables/usePlatform";

/**
 * The window's title bar, drawn by the page so it can hold extra buttons (the
 * "actions" slot). It stands in for the native one, so it behaves like it:
 * drag to move (Aero Snap included on Windows), double-click to maximise, and
 * minimise / maximise / close buttons on Windows and Linux. On macOS the
 * native traffic lights stay, over a transparent title bar, so this only
 * leaves room for them. On Windows the icon and a right-click on the bar also
 * open the window menu (Restore, Move, Size...), and double-clicking the icon
 * closes the window, and the bar takes the system's accent colour when Windows
 * is set to colour title bars.
 */
const props = defineProps<{ platform: Platform }>();

const title = "Go Timers";

/** macOS keeps its own window buttons (and puts no icon in a title bar). */
const ownButtons = computed(() => props.platform !== "mac");

/** Only Windows has a window menu to show (see windowmenu_windows.go). */
const hasWindowMenu = computed(() => props.platform === "windows");

const bar = ref<HTMLElement | null>(null);
const icon = ref<HTMLElement | null>(null);

/** Windows' title bar colours ("" = keep the app's own); see titlebar_windows.go. */
const systemColours = ref({ active: "", inactive: "" });

/** Re-read on each activation: Windows sends no event the page can see when
 *  the accent colour changes, and changing it means visiting Settings, so the
 *  window is reactivated afterwards anyway. */
async function refreshColours(): Promise<void> {
  if (props.platform === "windows") {
    systemColours.value = await TimerService.GetTitleBarColours();
  }
}

/** Microsoft's test for a light colour (dark text on it), as Windows uses for
 *  title bar text. */
function isLight(hex: string): boolean {
  const n = parseInt(hex.slice(1), 16);
  const r = (n >> 16) & 0xff;
  const g = (n >> 8) & 0xff;
  const b = n & 0xff;
  return 5 * g + 2 * r + b > 8 * 128;
}

/** Background and text for the bar's current state, or nothing to keep the
 *  app's own dark bar. */
const barStyle = computed(() => {
  const bg = active.value ? systemColours.value.active : systemColours.value.inactive;
  if (!bg) {
    return {};
  }
  return { background: bg, color: isLight(bg) ? "#000" : "#fff", borderBottomColor: "transparent" };
});

const maximised = ref(false);
const active = ref(document.hasFocus());

let frame = 0;

/** Turns the Wails runtime's edge resizing (and its resize cursor) on or off
 *  in the page only. A maximised window can't be resized, but the runtime
 *  doesn't know that and keeps offering its edges. Window.SetResizable would
 *  tell it, but on Windows it also drops WS_THICKFRAME, which a frameless
 *  window needs for its shadow, snapping and maximised size. */
function setEdgesResizable(on: boolean): void {
  const wails = (window as { _wails?: { setResizable?: (on: boolean) => void } })._wails;
  wails?.setResizable?.(on);
}

/** Maximising can happen without our button (Aero Snap, Win+Up, double-click),
 *  but it always resizes the page, so follow resizes to keep the glyph right
 *  and the edges resizable only when the window can be resized. */
function onResize(): void {
  if (frame) {
    return;
  }
  frame = requestAnimationFrame(async () => {
    frame = 0;
    maximised.value = await Window.IsMaximised();
    if (ownButtons.value) {
      setEdgesResizable(!maximised.value);
    }
  });
}

function onFocus(): void {
  active.value = true;
  void refreshColours();
}

function onBlur(): void {
  active.value = false;
}

/** Double-clicking the bar (not a button in it) toggles maximise, as on a
 *  native title bar. macOS is left to the Wails runtime, which applies the
 *  user's system setting (zoom or minimise) and stops the event first. */
function onDoubleClick(event: MouseEvent): void {
  if (!ownButtons.value || event.button !== 0) {
    return;
  }
  if ((event.target as Element).closest("button, .actions, .icon")) {
    return;
  }
  void Window.ToggleMaximise();
}

/** CSS pixels to the physical pixels Go works in; devicePixelRatio covers
 *  both the screen's scaling and the page's zoom. */
function physical(css: number): number {
  return Math.round(css * window.devicePixelRatio);
}

/** True while the pointer is on a window edge, where a press resizes. */
function onResizeEdge(): boolean {
  return document.body.style.cursor.endsWith("resize");
}

/** Pressing the icon opens the window menu just below the bar, as natively;
 *  pressing it again quickly (a double-click) closes the window, which Go
 *  detects since the menu has the mouse by then. */
function onIconDown(event: MouseEvent): void {
  if (!hasWindowMenu.value || event.button !== 0 || onResizeEdge() || !bar.value || !icon.value) {
    return;
  }
  const r = icon.value.getBoundingClientRect();
  void TimerService.ShowWindowMenu({
    x: 0,
    y: physical(bar.value.getBoundingClientRect().bottom),
    fromIcon: true,
    iconLeft: physical(r.left),
    iconTop: physical(r.top),
    iconRight: physical(r.right),
    iconBottom: physical(r.bottom),
  });
}

/** Right-clicking the bar (not a button in it) opens the window menu at the
 *  pointer, in place of the browser's own context menu. */
function onContextMenu(event: MouseEvent): void {
  if (!hasWindowMenu.value || (event.target as Element).closest("button, .actions")) {
    return;
  }
  event.preventDefault();
  void TimerService.ShowWindowMenu({
    x: physical(event.clientX),
    y: physical(event.clientY),
    fromIcon: false,
    iconLeft: 0,
    iconTop: 0,
    iconRight: 0,
    iconBottom: 0,
  });
}

/** The bar's height, shared so the rest of the page (e.g. a dialog's
 *  backdrop) can keep clear of it. */
function setHeightVar(value: string): void {
  document.documentElement.style.setProperty("--titlebar-height", value);
}

onMounted(() => {
  setHeightVar(props.platform === "mac" ? "28px" : "32px");
  window.addEventListener("resize", onResize);
  window.addEventListener("focus", onFocus);
  window.addEventListener("blur", onBlur);
  onResize();
  void refreshColours();
});

onUnmounted(() => {
  setHeightVar("0px");
  if (ownButtons.value) {
    setEdgesResizable(true);
  }
  window.removeEventListener("resize", onResize);
  window.removeEventListener("focus", onFocus);
  window.removeEventListener("blur", onBlur);
  if (frame) {
    cancelAnimationFrame(frame);
  }
});
</script>

<template>
  <header
    ref="bar"
    class="titlebar"
    :class="{ inactive: !active }"
    :style="barStyle"
    :data-platform="platform"
    @dblclick="onDoubleClick"
    @contextmenu="onContextMenu"
  >
    <img
      v-if="ownButtons"
      ref="icon"
      class="icon"
      src="/icon.png"
      alt=""
      draggable="false"
      @mousedown="onIconDown"
    />
    <span class="title">{{ title }}</span>

    <div class="actions">
      <slot name="actions" />
    </div>

    <!-- Like native caption buttons these are mouse-only (not tab stops);
         the keyboard has Alt+F4, Win+Up and so on. -->
    <div v-if="ownButtons" class="controls">
      <button class="control" tabindex="-1" title="Minimise" aria-label="Minimise" @click="Window.Minimise()">
        <svg viewBox="0 0 10 10" aria-hidden="true"><path d="M0 5.5h10" /></svg>
      </button>
      <button
        class="control"
        tabindex="-1"
        :title="maximised ? 'Restore' : 'Maximise'"
        :aria-label="maximised ? 'Restore' : 'Maximise'"
        @click="Window.ToggleMaximise()"
      >
        <svg v-if="maximised" viewBox="0 0 10 10" aria-hidden="true">
          <rect x="0.5" y="2.5" width="7" height="7" />
          <path d="M2.5 2.5v-2h7v7h-2" />
        </svg>
        <svg v-else viewBox="0 0 10 10" aria-hidden="true"><rect x="0.5" y="0.5" width="9" height="9" /></svg>
      </button>
      <button class="control close" tabindex="-1" title="Close" aria-label="Close" @click="Window.Close()">
        <svg viewBox="0 0 10 10" aria-hidden="true"><path class="diagonal" d="M0 0l10 10M10 0L0 10" /></svg>
      </button>
    </div>
  </header>
</template>

<style scoped>
.titlebar {
  /* Wails moves the window when this is dragged; buttons opt out below. */
  --wails-draggable: drag;
  position: relative;
  z-index: 20;
  flex: none;
  height: var(--titlebar-height);
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--surface);
  border-bottom: 1px solid var(--line);
  color: var(--text);
  font-size: 12px;
  /* No cursor of its own (nor on the buttons): the Wails runtime shows the
     resize cursor along the window's top edge by setting it on <body>, and
     anything set here would hide it. */
}

.titlebar.inactive {
  color: var(--muted);
}

.icon {
  width: 16px;
  height: 16px;
  margin-left: 8px;
  pointer-events: none;
}

/* Windows: the icon opens the window menu, over a caption-high square like
   the native one, rather than dragging the window. It sits 12px in, mostly
   clear of the window's top-left resize corner (the Wails runtime's 5px edge
   plus 10px corner allowance, i.e. 15px), so pointing at it rarely shows the
   resize cursor. */
[data-platform="windows"] .icon {
  --wails-draggable: no-drag;
  box-sizing: content-box;
  padding: 8px 0 8px 12px;
  margin: 0;
  pointer-events: auto;
}

.title {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.actions {
  --wails-draggable: no-drag;
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}

.controls {
  --wails-draggable: no-drag;
  display: flex;
  align-self: stretch;
}

/* The app's own buttons (the "actions" slot) are styled like the window
   buttons, via :slotted since the parent renders them. */
.control,
.actions :slotted(button) {
  display: grid;
  place-items: center;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
}

.actions :slotted(button:disabled) {
  opacity: 0.4;
}

.control svg {
  width: 10px;
  height: 10px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1;
  shape-rendering: crispEdges;
}

/* Icons in the app's buttons are drawn on a 16-unit grid, a little bigger
   than the window buttons' 10px glyphs, as Windows' own app icons are. */
.actions :slotted(svg) {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1;
}

.control svg .diagonal {
  shape-rendering: geometricPrecision;
}

/* Windows: flat 46x32 caption buttons filling the bar's height. */
[data-platform="windows"] .actions {
  align-self: stretch;
  gap: 0;
}

[data-platform="windows"] .control {
  width: 46px;
}

/* The app's own buttons are narrower than the window buttons, so a row of
   them doesn't look spread out. */
[data-platform="windows"] .actions :slotted(button) {
  width: 36px;
}

/* Tints of the text colour, so they suit an accent-coloured bar too. */
[data-platform="windows"] .control:hover,
[data-platform="windows"] .actions :slotted(button:enabled:hover) {
  background: color-mix(in srgb, currentColor 12%, transparent);
}

[data-platform="windows"] .control:active,
[data-platform="windows"] .actions :slotted(button:enabled:active) {
  background: color-mix(in srgb, currentColor 7%, transparent);
}

[data-platform="windows"] .close:hover {
  background: #c42b1c;
  color: #fff;
}

[data-platform="windows"] .close:active {
  background: #c42b1ccc;
  color: #fff;
}

/* Linux: GNOME/Adwaita-style round buttons. */
[data-platform="linux"] .controls {
  align-items: center;
  gap: 8px;
  padding: 0 8px;
}

[data-platform="linux"] .control,
[data-platform="linux"] .actions :slotted(button) {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
}

[data-platform="linux"] .control:hover,
[data-platform="linux"] .actions :slotted(button:enabled:hover) {
  background: rgba(255, 255, 255, 0.16);
}

[data-platform="linux"] .control:active,
[data-platform="linux"] .actions :slotted(button:enabled:active) {
  background: rgba(255, 255, 255, 0.22);
}

[data-platform="linux"] .actions :slotted(svg) {
  width: 12px;
  height: 12px;
}

[data-platform="linux"] .control svg {
  width: 8px;
  height: 8px;
}

/* macOS: room for the native traffic lights on the left, title centred. */
[data-platform="mac"] {
  padding: 0 8px 0 72px;
}

/* macOS: plain icon buttons, as in a Mac app's toolbar. */
[data-platform="mac"] .actions :slotted(button) {
  width: 24px;
  height: 22px;
  border-radius: 5px;
}

[data-platform="mac"] .actions :slotted(button:enabled:hover) {
  background: rgba(255, 255, 255, 0.1);
}

[data-platform="mac"] .title {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  max-width: calc(100% - 160px);
  font-weight: 600;
  pointer-events: none;
}
</style>
