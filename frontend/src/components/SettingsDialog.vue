<script setup lang="ts">
import { ref, watch } from "vue";

import type { Prefs } from "../composables/useTimers";
import DialogShell from "./DialogShell.vue";

/** The app's general settings, opened from the title bar's cog button. The
 *  presets and the alarm sound are in PresetsDialog. */
const props = defineProps<{
  preferences: Prefs;
  /** Opens the native folder picker and resolves to the chosen path, or
   *  undefined if the user cancelled it or it failed. */
  pickSyncFolder: () => Promise<string | undefined>;
  /** Opens the settings file's folder in the system file manager. */
  openSettingsFolder: () => Promise<void>;
}>();

const emit = defineEmits<{
  save: [preferences: Prefs];
  close: [];
}>();

/** Run at login. Like every other field, only applied (by Go) on Save. */
const autostart = ref(false);
/** Folder timers are shared through ("" = not shared), and this device's name. */
const syncFolder = ref("");
const syncName = ref("");

/** True while the native folder picker is open; see PresetsDialog's
 *  pickingSound for why the dialog can't close meanwhile. */
const picking = ref(false);

async function onChooseSyncFolder(): Promise<void> {
  if (picking.value) {
    return;
  }
  picking.value = true;
  try {
    const path = await props.pickSyncFolder();
    if (path) {
      syncFolder.value = path;
    }
  } finally {
    picking.value = false;
  }
}

/** Reload the form whenever the stored preferences change, including after a
 *  save, so the user sees the values as they were actually stored. */
watch(
  () => props.preferences,
  (prefs) => {
    autostart.value = prefs.autostart;
    syncFolder.value = prefs.sync.folder;
    syncName.value = prefs.sync.deviceName;
  },
  { immediate: true, deep: true },
);

/** Saves this dialog's part of the preferences; the rest is kept as it is. */
function save(): void {
  emit("save", {
    ...props.preferences,
    autostart: autostart.value,
    sync: { ...props.preferences.sync, folder: syncFolder.value, deviceName: syncName.value },
  });
}
</script>

<template>
  <DialogShell
    title="Settings"
    :busy="picking"
    :open-settings-folder="openSettingsFolder"
    @close="emit('close')"
    @save="save"
  >
    <label
      class="check startup"
      :title="preferences.autostartAvailable ? '' : 'Not available in this build'"
    >
      <input v-model="autostart" type="checkbox" :disabled="!preferences.autostartAvailable" />
      <span>Run Timers at startup</span>
    </label>

    <h3>Share timers</h3>
    <div class="picked">
      <p class="current">
        <template v-if="syncFolder">{{ syncFolder }}</template>
        <template v-else>Not shared - timers stay on this device</template>
      </p>
      <div class="picked-actions">
        <button :disabled="picking" @click="onChooseSyncFolder">Choose folder&hellip;</button>
        <button v-if="syncFolder" @click="syncFolder = ''">Stop sharing</button>
      </div>
      <input
        v-if="syncFolder"
        v-model="syncName"
        type="text"
        maxlength="40"
        placeholder="This device's name (e.g. Home PC)"
        aria-label="This device's name"
      />
      <p class="note">
        See timers on all your devices using this shared location.
        You can use cloud storage like Google Drive, DropBox, etc or
        peer-to-peer file synchronisation like SyncThing (recommended).
        For best results also ensure your clocks are aligned.
      </p>
    </div>
  </DialogShell>
</template>

<!-- The frame and the controls common to every dialog are styled by
     DialogShell; these are this dialog's own. -->
<style scoped>
/* First thing in the dialog body. */
.startup {
  margin-top: 12px;
}

.startup:has(input:disabled) {
  opacity: 0.5;
}
</style>
