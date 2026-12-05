<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from "vue";

import AlarmDialog from "./components/AlarmDialog.vue";
import BellIcon from "./components/BellIcon.vue";
import CogIcon from "./components/CogIcon.vue";
import NewTimerForm from "./components/NewTimerForm.vue";
import PresetBar from "./components/PresetBar.vue";
import PresetsDialog from "./components/PresetsDialog.vue";
import SettingsDialog from "./components/SettingsDialog.vue";
import TimerCard from "./components/TimerCard.vue";
import TitleBar from "./components/TitleBar.vue";
import { startAlarm, stopAlarm, unlockAudio, type AlarmOptions } from "./composables/useAlarm";
import { usePlatform } from "./composables/usePlatform";
import { useTicker } from "./composables/useTicker";
import { useTimers } from "./composables/useTimers";

const now = useTicker();
const platform = usePlatform();
const {
  timers,
  preferences,
  presetColors,
  error,
  loading,
  alarming,
  justExpired,
  load,
  create,
  pause,
  resume,
  restart,
  dismiss,
  setRepeat,
  rename,
  remove,
  savePreferences,
  pickAlarmFile,
  pickSyncFolder,
  openSettingsFolder,
} = useTimers();

/** The dialogs that are open, bottom first: Settings (the title bar's cog),
 *  Alarm (its bell) or Presets (the presets' Edit button). Usually one, but
 *  Presets' Default Alarm button opens Alarm over it, and closing Alarm goes
 *  back to Presets with its edits as they were. */
type Dialog = "settings" | "alarm" | "presets";
const dialogs = ref<Dialog[]>([]);

function openDialog(d: Dialog): void {
  if (!dialogs.value.includes(d)) {
    dialogs.value = [...dialogs.value, d];
  }
}

const isOpen = (d: Dialog): boolean => dialogs.value.includes(d);

/** The buttons that open a dialog, in the title bar (or at the top of the
 *  page where there is no title bar), in order. */
const dialogButtons = [
  { dialog: "settings", title: "Settings", icon: CogIcon },
  { dialog: "alarm", title: "Alarm", icon: BellIcon },
] as const;
const cards = ref<HTMLElement | null>(null);

function alarmOptions(): AlarmOptions {
  const alarm = preferences.value.alarm;
  return {
    startVolume: alarm.startVolume,
    endVolume: alarm.endVolume,
    rampSeconds: alarm.rampSeconds,
    muted: alarm.muted,
    soundFile: alarm.soundFile,
  };
}

/**
 * The alarm follows the state rather than the event.
 *
 * Driving it from "is any timer alarming" covers the awkward case for free: a
 * timer that expired while the app was closed comes back already marked as
 * alarming, so it sounds on launch without needing an event that nothing was
 * listening for at the time.
 */
watch(alarming, (on) => {
  if (on) {
    startAlarm(alarmOptions());
  } else {
    stopAlarm();
  }
});

/** Bring a timer that has just gone off into view; with many timers running the
 *  one that finished may well be scrolled off screen. */
watch(justExpired, async (ids) => {
  if (ids.length === 0) {
    return;
  }
  await nextTick();
  const card = cards.value?.querySelector(`[data-timer-id="${ids[0]}"]`);
  card?.scrollIntoView({ behavior: "smooth", block: "nearest" });
});

/** The cards on screen, by timer id, so a new timer's name can be selected. */
const cardRefs = new Map<string, InstanceType<typeof TimerCard>>();

function setCardRef(id: string, card: unknown): void {
  if (card) {
    cardRefs.set(id, card as InstanceType<typeof TimerCard>);
  } else {
    cardRefs.delete(id);
  }
}

/** A new timer's name is selected straight away, so the user can just type
 *  a name (or press Enter or click away to keep the one it has). */
async function editNewTimer(id: string | null): Promise<void> {
  if (id === null) {
    return;
  }
  await nextTick();
  await cardRefs.get(id)?.startEdit();
}

async function startPreset(seconds: number, label: string, color: string, repeat: boolean): Promise<void> {
  await editNewTimer(await create(0, 0, seconds, label, color, repeat));
}

/** A timer from the time controls starts unnamed ("Untitled"); its name is
 *  selected so it can be named straight away. */
async function startManual(hours: number, minutes: number, seconds: number): Promise<void> {
  await editNewTimer(await create(hours, minutes, seconds, ""));
}

/** The list builds upwards from the time controls, so when a timer is added
 *  (or the saved ones load) scroll to the bottom, where the newest one is. */
watch(
  () => timers.value.length,
  async (count, previous) => {
    if (count <= previous) {
      return;
    }
    await nextTick();
    cards.value?.scrollTo({ top: cards.value.scrollHeight });
  },
);

async function onSave(next: typeof preferences.value): Promise<void> {
  if (await savePreferences(next)) {
    closeDialog();
  }
}

/** Closes the top dialog (the one shown), uncovering any below it. */
function closeDialog(): void {
  stopTest();
  dialogs.value = dialogs.value.slice(0, -1);
}

/** How long a Test keeps playing once the ramp has reached full volume. */
const testTailMs = 3000;

let testTimeout: ReturnType<typeof setTimeout> | null = null;

/** True while a Test preview is playing, so the dialog can offer Stop. */
const testing = ref(false);

/**
 * Plays a preview using whatever is currently on screen in the Alarm
 * dialog, not the last-saved preferences -- otherwise Test would keep
 * previewing stale values until the user hits Save and reopens the dialog.
 * It runs for the whole ramp plus a few seconds so the rise can be heard --
 * unless start and end volume are equal, when there is no rise to hear -- and
 * the dialog shows Stop in the meantime.
 */
function testAlarm(alarm: Omit<AlarmOptions, "muted">): void {
  stopTest();
  startAlarm({ ...alarm, muted: false });
  testing.value = true;
  const rampMs = alarm.startVolume < alarm.endVolume ? alarm.rampSeconds * 1000 : 0;
  testTimeout = setTimeout(stopTest, rampMs + testTailMs);
}

function stopTest(): void {
  if (testTimeout !== null) {
    clearTimeout(testTimeout);
    testTimeout = null;
  }
  if (!testing.value) {
    return;
  }
  testing.value = false;
  // Never silence a real alarm that started while the sample was playing.
  if (!alarming.value) {
    stopAlarm();
  }
}

/**
 * WebView2 follows Chromium's autoplay policy: an AudioContext built before any
 * user interaction stays suspended and plays nothing. Unlocking on the first
 * pointer or key event means the alarm is always armed by the time a timer the
 * user set can possibly finish.
 */
function armAudio(): void {
  unlockAudio();
  window.removeEventListener("pointerdown", armAudio);
  window.removeEventListener("keydown", armAudio);
}

onMounted(() => {
  window.addEventListener("pointerdown", armAudio);
  window.addEventListener("keydown", armAudio);
  void load();
});

onUnmounted(() => {
  window.removeEventListener("pointerdown", armAudio);
  window.removeEventListener("keydown", armAudio);
  if (testTimeout !== null) {
    clearTimeout(testTimeout);
  }
  stopAlarm();
});
</script>

<template>
  <div class="window">
    <TitleBar v-if="platform" :platform="platform">
      <template #actions>
        <!-- Off while a dialog is open: opening another would leave the
             first one's edits neither saved nor cancelled. -->
        <button
          v-for="b in dialogButtons"
          :key="b.dialog"
          tabindex="-1"
          :title="b.title"
          :aria-label="b.title"
          :disabled="dialogs.length > 0"
          @click="openDialog(b.dialog)"
        >
          <component :is="b.icon" />
        </button>
      </template>
    </TitleBar>

    <main class="app">
      <!-- With no title bar (the server build, opened in a browser) these
           buttons sit at the top of the page instead. -->
      <div v-if="!platform" class="page-actions">
        <button
          v-for="b in dialogButtons"
          :key="b.dialog"
          class="page-action"
          :title="b.title"
          :aria-label="b.title"
          :disabled="dialogs.length > 0"
          @click="openDialog(b.dialog)"
        >
          <component :is="b.icon" />
        </button>
      </div>

      <p v-if="error" class="error" role="alert">{{ error }}</p>

      <!-- Fills the space above the time controls, builds up from the bottom,
           and scrolls once there are more timers than fit. -->
      <section ref="cards" class="cards">
        <TimerCard
          v-for="timer in timers"
          :key="timer.id"
          :ref="(card) => setCardRef(timer.id, card)"
          :data-timer-id="timer.id"
          :timer="timer"
          :now="now"
          @pause="pause"
          @resume="resume"
          @restart="restart"
          @dismiss="dismiss"
          @repeat="setRepeat"
          @rename="rename"
          @remove="remove"
        />

        <p v-if="!loading && timers.length === 0" class="empty">
          No timers are running.<br/>
          Choose a preset using the buttons, OR<br/>
          click and drag the time controls and select Start.
        </p>
      </section>

      <section class="panel">
        <NewTimerForm @start="startManual" />
      </section>

      <!-- Below the time controls, which leaves room under them for dragging
           a value down. -->
      <section class="panel">
        <PresetBar :presets="preferences.presets" @start="startPreset" @edit="openDialog('presets')" />
      </section>

      <SettingsDialog
        v-if="isOpen('settings')"
        :preferences="preferences"
        :pick-sync-folder="pickSyncFolder"
        :open-settings-folder="openSettingsFolder"
        @save="onSave"
        @close="closeDialog"
      />
      <PresetsDialog
        v-if="isOpen('presets')"
        :preferences="preferences"
        :preset-colors="presetColors"
        :open-settings-folder="openSettingsFolder"
        @save="onSave"
        @close="closeDialog"
        @alarm="openDialog('alarm')"
      />
      <!-- After Presets, so it is drawn over it when opened from there. -->
      <AlarmDialog
        v-if="isOpen('alarm')"
        :preferences="preferences"
        :pick-alarm-file="pickAlarmFile"
        :open-settings-folder="openSettingsFolder"
        :testing="testing"
        @save="onSave"
        @close="closeDialog"
        @test="testAlarm"
        @stop-test="stopTest"
      />
    </main>
  </div>
</template>

<style scoped>
/* Exactly the window's height: the title bar (where there is one) on top and
   the app filling the rest. */
.window {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.app {
  width: 100%;
  max-width: 640px;
  margin: 0 auto;
  padding: 18px 18px 28px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  /* Whatever height the title bar leaves (padding included), so the timer
     list in the middle takes up whatever is left and scrolls, rather than
     the page. */
  flex: 1;
  min-height: 0;
}

/* The page's own row of buttons where there is no title bar to hold them.
   The negative margin tucks it into the page's top padding. */
.page-actions {
  display: flex;
  justify-content: flex-end;
  gap: 2px;
  margin: -10px -8px -6px 0;
}

.page-action {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
}

.page-action svg {
  width: 16px;
  height: 16px;
}

.page-action:hover:enabled {
  background: var(--surface-raised);
  color: var(--text);
}

.page-action:disabled {
  opacity: 0.4;
  cursor: default;
}

.panel {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.cards {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
  scrollbar-width: thin;
  scrollbar-color: var(--line-bright) transparent;
}

/* Anchors the list to the bottom, next to the time controls. An auto top
   margin rather than justify-content: flex-end, which would push overflowing
   timers out of reach above the top of the scroll area. */
.cards > :first-child {
  margin-top: auto;
}

.empty {
  color: var(--muted);
  font-size: 0.85rem;
  text-align: center;
  padding: 28px 0;
  margin: 0;
}

.error {
  background: var(--danger-soft);
  border: 1px solid var(--danger);
  color: var(--text);
  border-radius: 8px;
  padding: 8px 12px;
  font-size: 0.82rem;
  margin: 0;
}
</style>
