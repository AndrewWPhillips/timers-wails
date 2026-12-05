<script setup lang="ts">
import { computed, ref, watch } from "vue";

import type { Alarm } from "../../bindings/github.com/andrewwphillips/timers-wails/internal/settings";
import type { Prefs } from "../composables/useTimers";
import { vDragNumber } from "../directives/dragNumber";
import DialogShell from "./DialogShell.vue";

/** The alarm sound and its volume, opened from the title bar's bell button. */
const props = defineProps<{
  preferences: Prefs;
  /** Opens the native file picker and resolves to the chosen path, or
   *  undefined if the user cancelled it or it failed. Owned by the parent
   *  since it is a thin wrapper over the bound Go call. */
  pickAlarmFile: () => Promise<string | undefined>;
  /** Opens the settings file's folder in the system file manager. */
  openSettingsFolder: () => Promise<void>;
  /** True while a Test preview is playing, so the Test button offers Stop. */
  testing: boolean;
}>();

const emit = defineEmits<{
  save: [preferences: Prefs];
  close: [];
  // Carries the dialog's own in-progress values, not the last-saved ones, so
  // Test always previews what is currently on screen -- including edits that
  // have not been saved yet.
  test: [alarm: Alarm];
  "stop-test": [];
}>();

/**
 * True while the native "choose a sound" dialog is open.
 *
 * The picker is a separate OS-level window with its own lifecycle -- closing
 * this dialog does not close it. Without this guard, a user can (a) click
 * "Choose sound..." more than once, opening several native pickers at once,
 * and (b) close this dialog while one is still open, then confirm it
 * afterwards, updating soundFile on a dialog that already looks gone. While it
 * is set DialogShell disables every close path (X, Cancel, Save, the
 * backdrop), so the two dialogs behave like properly nested modals instead of
 * two independent windows.
 */
const pickingSound = ref(false);

/**
 * Picking a file only updates this dialog's own local state, exactly like
 * every other field here (the volume sliders, ...) -- it does not touch the
 * saved settings. It used to save immediately so Test could preview it before
 * the main Save was clicked, but that meant Cancel could not undo a pick the
 * way it undoes every other edit. Test no longer needs that: it passes this
 * exact (possibly unsaved) path straight to Go (see useAlarm.ts / alarm.go),
 * so there is nothing left that requires an early save.
 */
async function onChooseSound(): Promise<void> {
  if (pickingSound.value) {
    // Belt-and-braces: the button that triggers this is disabled while a pick
    // is already in flight, so this should be unreachable.
    return;
  }
  pickingSound.value = true;
  try {
    const path = await props.pickAlarmFile();
    if (path) {
      soundFile.value = path;
    }
  } finally {
    pickingSound.value = false;
  }
}

const startVolume = ref(0.8);
const endVolume = ref(0.8);
const rampSeconds = ref(60);
/** Start and end volume are equal, so the volume is constant and the ramp
 *  duration has no effect. (Start can never exceed end, so >= only ever
 *  matches equal values; both are rounded to 2dp, so the compare is exact.) */
const noRise = computed(() => startVolume.value >= endVolume.value);
const muted = ref(false);
const soundFile = ref("");

/** Slider granularity, and the lowest end volume (matches settings.VolumeStep
 *  in Go, which enforces the same on save). */
const volumeStep = 0.05;
const maxRampSeconds = 600;

const round2 = (v: number) => Math.round(v * 100) / 100;

/**
 * The start volume may equal the end volume but never exceed it. Rather than
 * block a drag at the other slider, the other slider is pushed along:
 * dragging start above end carries end up with it, and dragging end below
 * start carries start down.
 */
function onStartVolume(event: Event): void {
  const v = round2(Number((event.target as HTMLInputElement).value));
  startVolume.value = v;
  if (endVolume.value < v) {
    endVolume.value = Math.max(v, volumeStep);
  }
}

/** The end volume never goes below one step -- an end of zero would just be
 *  a silent alarm, which is what the Silent checkbox is for. The clamped value
 *  is written back to the slider: if it leaves the model unchanged, Vue has
 *  nothing to re-render and the thumb would stay where it was dragged. */
function onEndVolume(event: Event): void {
  const input = event.target as HTMLInputElement;
  const v = Math.max(volumeStep, round2(Number(input.value)));
  endVolume.value = v;
  input.value = String(v);
  if (startVolume.value > v) {
    startVolume.value = v;
  }
}

function rampValue(): number {
  const n = Number(rampSeconds.value);
  return Number.isFinite(n) ? Math.min(maxRampSeconds, Math.max(0, Math.floor(n))) : 0;
}

function alarmValues(): Alarm {
  return {
    soundFile: soundFile.value,
    startVolume: startVolume.value,
    endVolume: endVolume.value,
    rampSeconds: rampValue(),
    muted: muted.value,
  };
}

/** Reload the form whenever the stored preferences change, including after a
 *  save, so the user sees the values as they were actually stored. */
watch(
  () => props.preferences,
  (prefs) => {
    startVolume.value = prefs.alarm.startVolume;
    endVolume.value = prefs.alarm.endVolume;
    rampSeconds.value = prefs.alarm.rampSeconds;
    muted.value = prefs.alarm.muted;
    soundFile.value = prefs.alarm.soundFile;
  },
  { immediate: true, deep: true },
);

/** Saves this dialog's part of the preferences; the rest is kept as it is. */
function save(): void {
  emit("save", { ...props.preferences, alarm: alarmValues() });
}

function clearSound(): void {
  soundFile.value = "";
}
</script>

<template>
  <DialogShell
    title="Alarm"
    :busy="pickingSound"
    :open-settings-folder="openSettingsFolder"
    @close="emit('close')"
    @save="save"
  >
    <!-- Silent sits at the top, above everything it disables. -->
    <label class="check silent">
      <input v-model="muted" type="checkbox" />
      <span>Silent &mdash; flash only, no sound</span>
    </label>

    <h3>Sound</h3>
    <div class="picked">
      <p class="current">
        <template v-if="soundFile">{{ soundFile }}</template>
        <template v-else>Built-in beep</template>
      </p>
      <div class="picked-actions">
        <button :disabled="pickingSound || muted" @click="onChooseSound">
          {{ pickingSound ? "Choosing…" : "Choose sound…" }}
        </button>
        <button v-if="soundFile" :disabled="muted" @click="clearSound">Use beep</button>
        <button v-if="testing" @click="emit('stop-test')">Stop</button>
        <button v-else :disabled="muted" @click="emit('test', alarmValues())">Test</button>
      </div>
    </div>

    <!-- Silent makes every control here meaningless, so the whole block is
         disabled and greyed out, not just the sliders. -->
    <div class="levels" :class="{ disabled: muted }">
      <label for="start-volume">Start volume</label>
      <input
        id="start-volume"
        :value="startVolume"
        type="range"
        min="0"
        max="1"
        :step="volumeStep"
        :disabled="muted"
        @input="onStartVolume"
      />
      <output for="start-volume">{{ Math.round(startVolume * 100) }}%</output>

      <label for="end-volume">End volume</label>
      <input
        id="end-volume"
        :value="endVolume"
        type="range"
        min="0"
        max="1"
        :step="volumeStep"
        :disabled="muted"
        @input="onEndVolume"
      />
      <output for="end-volume">{{ Math.round(endVolume * 100) }}%</output>

      <!-- With equal volumes there is nothing to rise, so the ramp is
           disabled too. Only dimmed here when not muted: when muted the
           whole block is already dimmed, and dimming again would compound. -->
      <label for="ramp-seconds" :class="{ dim: noRise && !muted }">Rise over</label>
      <span class="ramp" :class="{ dim: noRise && !muted }">
        <input
          id="ramp-seconds"
          v-model.number="rampSeconds"
          v-drag-number
          class="ramp-input"
          type="number"
          min="0"
          :max="maxRampSeconds"
          inputmode="numeric"
          :disabled="muted || noRise"
        />
        <span>seconds</span>
      </span>
      <span></span>
    </div>
  </DialogShell>
</template>

<!-- The frame and the controls common to every dialog are styled by
     DialogShell; these are this dialog's own. -->
<style scoped>
/* First thing in the dialog body. */
.silent {
  margin-top: 12px;
}

/* Label | control | value, as a grid so the three rows' sliders and values
   line up with each other. */
.levels {
  display: grid;
  grid-template-columns: auto 1fr 42px;
  align-items: center;
  gap: 8px 10px;
  margin-top: 14px;
  font-size: 0.82rem;
  color: var(--muted);
}

.levels input[type="range"] {
  width: 100%;
  min-width: 0;
  padding: 0;
}

.levels output {
  font-variant-numeric: tabular-nums;
  color: var(--text);
  text-align: right;
}

.ramp {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ramp-input {
  width: 56px;
  padding: 4px 4px;
  font-variant-numeric: tabular-nums;
  cursor: ns-resize;
}

/* Silent is ticked: none of these have any effect, so grey out the whole
   block, not just the inputs, so the values don't look live either. */
.levels.disabled {
  opacity: 0.4;
}

.levels input:disabled {
  cursor: default;
}

.levels .dim {
  opacity: 0.4;
}
</style>
