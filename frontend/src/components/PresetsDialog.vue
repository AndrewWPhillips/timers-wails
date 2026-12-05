<script setup lang="ts">
import { ref, watch } from "vue";

import type { Prefs } from "../composables/useTimers";
import { vDragNumber } from "../directives/dragNumber";
import { nextColor } from "../lib/colors";
import { formatDuration, splitDuration, toSeconds } from "../lib/format";
import BellIcon from "./BellIcon.vue";
import DialogShell from "./DialogShell.vue";

/** The preset buttons, opened from the presets' Edit button. The alarm sound
 *  is in AlarmDialog and the rest of the preferences in SettingsDialog. */
const props = defineProps<{
  preferences: Prefs;
  /** The fixed palette a new preset's colour is drawn from, fetched from Go
   *  by the parent (see useTimers.ts) so it is defined in exactly one place. */
  presetColors: string[];
  /** Opens the settings file's folder in the system file manager. */
  openSettingsFolder: () => Promise<void>;
}>();

const emit = defineEmits<{
  save: [preferences: Prefs];
  close: [];
  /** The Default Alarm button: open the Alarm dialog over this one. */
  alarm: [];
}>();

/** A preset broken into editable fields. */
interface Row {
  /** Stable identity for the v-for key, so a row's DOM (and the swatch being
   *  dragged) moves with it when the list is reordered. Never saved. */
  id: number;
  label: string;
  color: string;
  hours: number;
  minutes: number;
  seconds: number;
  /** Timers started from this preset have repeat on from the start. */
  repeat: boolean;
}

const rows = ref<Row[]>([]);
let nextRowId = 0;

/** Reload the form whenever the stored presets change, including after a
 *  save, so the user sees the values as they were actually stored.
 *
 *  Only the presets, compared by content: the Alarm dialog can be opened over
 *  this one and saved, which replaces the preferences, and that must not
 *  throw away preset edits made here that are not saved yet. */
watch(
  () => JSON.stringify(props.preferences.presets),
  () => {
    rows.value = props.preferences.presets.map((preset) => ({
      id: nextRowId++,
      label: preset.label,
      // Guards against a brief invalid value in the native colour input if a
      // legacy/empty colour is shown before a save round-trips through Go's
      // own repair logic.
      color: preset.color || props.presetColors[0] || "",
      repeat: preset.repeat ?? false,
      ...splitDuration(preset.seconds),
    }));
  },
  { immediate: true },
);

function field(value: number | string): number {
  const n = typeof value === "number" ? value : Number(value);
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0;
}

function rowSeconds(row: Row): number {
  return toSeconds(field(row.hours), field(row.minutes), field(row.seconds));
}

function addRow(): void {
  const color = nextColor(
    rows.value.map((r) => r.color),
    props.presetColors,
  );
  rows.value = [...rows.value, { id: nextRowId++, label: "", color, hours: 0, minutes: 10, seconds: 0, repeat: false }];
}

function removeRow(index: number): void {
  rows.value = rows.value.filter((_, i) => i !== index);
}

/**
 * Drag-to-reorder, using a preset's colour swatch as the handle.
 *
 * The swatch is still a native colour input, so a plain click must keep
 * opening the colour picker. The drag only engages once the pointer has
 * moved past a small threshold (as v-drag-number does); after a real drag
 * the click the browser fires on release is swallowed, so the picker does
 * not pop open at the end of every reorder.
 *
 * The row is moved live while dragging: whenever the pointer crosses the
 * midpoint of another row, the dragged row takes that row's place. Move and
 * up are tracked on window rather than through pointer capture, because the
 * swatch element is itself moved around the DOM as the list reorders, and
 * moving a node can drop its capture.
 */
const DRAG_THRESHOLD = 4;
const rowList = ref<HTMLUListElement | null>(null);
/** The row being dragged, once the drag has engaged (for its highlight). */
const draggingId = ref<number | null>(null);

function onSwatchPointerDown(row: Row, event: PointerEvent): void {
  if (event.button !== 0) {
    return;
  }
  const startY = event.clientY;
  const pointerId = event.pointerId;
  let engaged = false;

  const move = (e: PointerEvent): void => {
    if (e.pointerId !== pointerId) {
      return;
    }
    if (!engaged) {
      if (Math.abs(e.clientY - startY) < DRAG_THRESHOLD) {
        return;
      }
      engaged = true;
      draggingId.value = row.id;
      (event.target as HTMLElement).blur();
    }
    reorderTo(row.id, e.clientY);
  };

  const up = (e: PointerEvent): void => {
    if (e.pointerId !== pointerId) {
      return;
    }
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
    window.removeEventListener("pointercancel", up);
    if (!engaged) {
      return; // a plain click: let it open the colour picker as usual
    }
    draggingId.value = null;
    // The click (if any) follows straight after pointerup in the same task;
    // block it so the picker doesn't open. The timeout clears the blocker if
    // no click comes (e.g. released off the swatch, or pointercancel).
    const block = (c: MouseEvent): void => {
      c.preventDefault();
      c.stopPropagation();
    };
    window.addEventListener("click", block, { capture: true, once: true });
    setTimeout(() => window.removeEventListener("click", block, { capture: true }), 0);
  };

  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
  window.addEventListener("pointercancel", up);
}

/** Move the row with this id to the position under clientY: its new index is
 *  the number of other rows whose midpoint is above the pointer. The DOM
 *  read here is always up to date, since Vue re-renders in a microtask,
 *  before the next pointermove arrives. */
function reorderTo(id: number, clientY: number): void {
  const from = rows.value.findIndex((r) => r.id === id);
  const items = rowList.value?.children;
  if (from < 0 || !items || items.length !== rows.value.length) {
    return;
  }
  let to = 0;
  for (let i = 0; i < items.length; i++) {
    if (i === from) {
      continue;
    }
    const rect = items[i].getBoundingClientRect();
    if (rect.top + rect.height / 2 < clientY) {
      to++;
    }
  }
  if (to !== from) {
    const next = rows.value.slice();
    const [moved] = next.splice(from, 1);
    next.splice(to, 0, moved);
    rows.value = next;
  }
}

/** Saves this dialog's part of the preferences; the rest is kept as it is. */
function save(): void {
  const presets = rows.value
    .map((row) => ({
      // An empty label is filled in by Go from the duration, so the user does
      // not have to name every preset.
      label: row.label.trim(),
      color: row.color,
      seconds: rowSeconds(row),
      repeat: row.repeat,
    }))
    .filter((preset) => preset.seconds > 0);

  emit("save", { ...props.preferences, presets });
}
</script>

<template>
  <DialogShell
    title="Presets"
    :open-settings-folder="openSettingsFolder"
    @close="emit('close')"
    @save="save"
  >
    <div class="row row-header">
      <h3>Presets</h3>
      <span class="hms-heading" aria-hidden="true">
        <span class="col-heading">Hour</span>
        <span class="col-heading">Min</span>
        <span class="col-heading">Sec</span>
      </span>
      <span class="col-heading" aria-hidden="true">Rep</span>
      <span></span>
    </div>
    <ul ref="rowList" class="rows" :class="{ reordering: draggingId !== null }">
      <li
        v-for="(row, index) in rows"
        :key="row.id"
        class="row"
        :class="{ dragging: draggingId === row.id }"
      >
        <!-- Click to change the colour; drag to reorder the presets. A
             native colour input can't hold content, so the reorder icon
             is overlaid on it and lets every pointer event through. -->
        <span class="swatch-wrap">
          <input
            v-model="row.color"
            class="swatch"
            type="color"
            title="Click to change colour, drag to reorder"
            :aria-label="`Colour for ${row.label || 'preset'}`"
            @pointerdown="onSwatchPointerDown(row, $event)"
          />
          <svg
            class="reorder-icon"
            viewBox="0 0 14 12"
            aria-hidden="true"
          >
            <path d="M7 0.5 10.5 3.5H3.5Z M3.5 8.5H10.5L7 11.5Z" fill="currentColor" />
            <path d="M1 5H13M1 7H13" stroke="currentColor" stroke-width="1.1" />
          </svg>
        </span>
        <input v-model="row.label" class="label" type="text" maxlength="32" placeholder="Label" />
        <span class="hms">
          <input v-model="row.hours" v-drag-number class="num" type="number" min="0" max="99" aria-label="Hours" />
          <input v-model="row.minutes" v-drag-number class="num" type="number" min="0" max="59" aria-label="Minutes" />
          <input v-model="row.seconds" v-drag-number class="num" type="number" min="0" max="59" aria-label="Seconds" />
        </span>
        <input
          v-model="row.repeat"
          class="rep"
          type="checkbox"
          title="Timers started from this preset repeat"
          aria-label="Repeat"
        />
        <button class="icon danger" title="Remove" aria-label="Remove" @click="removeRow(index)">&times;</button>
      </li>
    </ul>
    <div class="list-actions">
      <button class="add" @click="addRow">+ Add preset</button>
      <!-- The alarm every preset sounds (for now the only alarm there is). -->
      <button class="default-alarm" title="Open the Alarm settings" @click="emit('alarm')">
        <BellIcon />
        <span>Default Alarm</span>
      </button>
    </div>
    <p v-if="rows.length === 0" class="note">
      No presets - selecting Save will use the defaults.
    </p>

    <template #summary>
      {{ rows.length }} preset<template v-if="rows.length !== 1">s</template>
      <template v-if="rows.length">
        &middot; {{ rows.map((r) => formatDuration(rowSeconds(r))).join(", ") }}
      </template>
    </template>
  </DialogShell>
</template>

<!-- The frame and the controls common to every dialog are styled by
     DialogShell; these are this dialog's own. -->
<style scoped>
.row-header h3 {
  /* Spans the swatch and label columns, so the heading starts flush left
     rather than indented by the swatch. */
  grid-column: 1 / 3;
  /* Same implicit min-width: auto issue as .label -- without this, "Presets"
     forces the 1fr column wider than the data rows' label input can match,
     shifting every column after it out of alignment at narrow widths. */
  min-width: 0;
}

.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.row-header {
  margin-bottom: 2px;
}

/* Grid, not flex: the header row and every preset row need identical column
   widths so the group headings line up exactly with the inputs below them.
   Every column is a fixed width, not auto -- the header row's cells are
   either empty or hold short static text, while the data rows' hold real
   inputs/buttons; with auto columns that mismatch would make the two rows
   compute a different width for the flexible label column and throw the
   alignment off. Hour/min/sec are grouped into one column (a tight inner
   flex row, see .hms below) so they sit close together and leave more of
   the narrow dialog to the label. */
.row {
  display: grid;
  grid-template-columns: 28px 1fr 124px 22px 20px;
  align-items: center;
  gap: 3px;
  border-radius: 8px;
}

/* The row being dragged by its swatch: lifted slightly so it is clear which
   one is moving as the others shuffle past it. */
.row.dragging {
  background: var(--surface-raised);
  box-shadow: 0 0 0 2px var(--accent);
}

/* While reordering, keep the grabbing cursor everywhere (the pointer soon
   leaves the swatch) and stop the drag selecting text in the label inputs. */
.rows.reordering,
.rows.reordering * {
  cursor: grabbing !important;
  user-select: none;
}

.hms-heading,
.hms {
  display: flex;
  align-items: center;
  gap: 2px;
}

.hms-heading {
  /* Anchored to the bottom of the (taller, h3-containing) header row, same
     reason as .col-heading below. */
  align-self: end;
}

/* The per-preset repeat checkbox, centred under its "Rep" heading. */
.rep {
  justify-self: center;
  margin: 0;
  padding: 0;
  cursor: pointer;
}

.hms-heading .col-heading {
  width: 40px; /* matches .num */
}

.col-heading {
  /* Anchored to the bottom of the (taller, h3-containing) header row, so it
     sits immediately above the input column it labels rather than floating
     in the middle of the row. */
  align-self: end;
  text-align: center;
  font-size: 0.5rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--muted);
}

.label {
  /* Grid items get an implicit min-width: auto, which stops them shrinking
     below their content's intrinsic width -- without this override, the
     label input would refuse to shrink and overflow the row at narrow
     window widths, defeating the whole point of the 1fr column. */
  min-width: 0;
}

.num {
  width: 40px;
  /* Tighter than the generic input padding -- at 40px wide, a 2-digit value
     plus the native spinner arrows needs the extra room to avoid clipping. */
  padding: 6px 2px;
  font-variant-numeric: tabular-nums;
  cursor: ns-resize;
}

.num.is-scrubbing {
  border-color: var(--accent);
  background: var(--surface-raised);
}

.swatch {
  width: 28px;
  height: 28px;
  padding: 2px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--surface);
  /* A normal arrow, not a hand: the grabbing cursor only appears once a drag
     has actually engaged (see .reordering). */
  cursor: default;
  /* Lets a touch drag on the swatch reorder rather than scroll the dialog. */
  touch-action: none;
}

.swatch-wrap {
  position: relative;
  display: block;
  width: 28px;
  height: 28px;
}

.swatch-wrap .swatch {
  display: block;
}

/* Centred over the swatch; pointer-events: none so clicks and drags land on
   the colour input underneath. */
.reorder-icon {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 14px;
  height: 12px;
  transform: translate(-50%, -50%);
  pointer-events: none;
  /* A fixed mid grey whatever the swatch colour -- a subtle hint, so it is
     fine if it is faint on some colours. */
  color: #606060;
}

.swatch::-webkit-color-swatch-wrapper {
  padding: 2px;
}

.swatch::-webkit-color-swatch {
  border: none;
  border-radius: 4px;
}

.icon.danger:hover {
  color: var(--danger);
}

.icon.danger {
  width: 20px;
  padding: 4px 0;
}

/* "+ Add preset" on the left, "Default Alarm" on the right. */
.list-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.default-alarm {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.add {
  background: none;
  border: 1px dashed var(--line-bright);
  color: var(--muted);
  border-radius: 8px;
  padding: 7px 12px;
  font-size: 0.82rem;
  cursor: pointer;
}

.add:hover {
  color: var(--text);
}
</style>
