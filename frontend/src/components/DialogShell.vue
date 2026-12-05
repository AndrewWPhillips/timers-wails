<script setup lang="ts">
/**
 * The frame shared by the app's dialogs (Settings, Presets): a backdrop below
 * the title bar, a header with the title and a close button, a scrolling body
 * (the default slot) and a footer with Cancel and Save (and an optional
 * summary, the "summary" slot).
 *
 * The dialogs edit a copy of the preferences and only apply it on Save, so
 * every way of closing is Cancel. While `busy` (a native file or folder picker
 * is open, which is a separate window this dialog can't close) every close
 * and Save is disabled, so the picker can't later update a dialog that has
 * already gone.
 */
const props = defineProps<{
  title: string;
  busy?: boolean;
  /** Opens the settings file's folder; clicking the title calls it. */
  openSettingsFolder?: () => Promise<void>;
}>();

const emit = defineEmits<{
  close: [];
  save: [];
}>();

function requestClose(): void {
  if (!props.busy) {
    emit("close");
  }
}
</script>

<template>
  <div class="backdrop" @click.self="requestClose()">
    <section class="dialog" role="dialog" aria-modal="true" :aria-label="title">
      <header class="head">
        <h2>
          <!-- Clicking the title opens the folder holding the settings file. -->
          <button
            v-if="openSettingsFolder"
            class="title-btn"
            title="Open the settings folder"
            @click="openSettingsFolder()"
          >
            {{ title }}
          </button>
          <template v-else>{{ title }}</template>
        </h2>
        <button class="icon" aria-label="Close" :disabled="busy" @click="requestClose()">&times;</button>
      </header>

      <div class="body">
        <slot />
      </div>

      <footer class="foot">
        <p class="summary"><slot name="summary" /></p>
        <div class="buttons">
          <button :disabled="busy" @click="requestClose()">Cancel</button>
          <button class="primary" :disabled="busy" @click="emit('save')">Save</button>
        </div>
      </footer>
    </section>
  </div>
</template>

<style scoped>
.backdrop {
  position: fixed;
  /* Below the title bar, which must stay usable (drag, close) as a native
     one would while the dialog is open. */
  inset: var(--titlebar-height) 0 0 0;
  background: rgba(0, 0, 0, 0.55);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  z-index: 10;
}

.dialog {
  background: var(--bg);
  border: 1px solid var(--line-bright);
  border-radius: 14px;
  width: min(560px, 100%);
  max-height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.head,
.foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 16px;
}

.head {
  border-bottom: 1px solid var(--line);
}

.foot {
  border-top: 1px solid var(--line);
}

.head h2 {
  margin: 0;
  font-size: 1rem;
}

/* The title, as a plain-looking button: clicking it opens the settings
   folder. Overrides the dialog's general button styling. */
.title-btn {
  background: none;
  border: none;
  padding: 0;
  font: inherit;
  color: inherit;
  cursor: pointer;
}

.title-btn:hover,
.title-btn:focus-visible {
  border: none;
  outline: none;
  text-decoration: underline dotted;
  text-underline-offset: 3px;
}

.body {
  padding: 4px 16px 16px;
  overflow-y: auto;
}

.summary {
  margin: 0;
  font-size: 0.74rem;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.buttons {
  display: flex;
  gap: 6px;
}
</style>

<!-- Not scoped: the controls inside a dialog's body belong to the dialog that
     fills the slot, so scoped rules here would not reach them. Every rule is
     under .dialog, so nothing outside a dialog is affected; a dialog's own
     scoped rules (one class plus its scope attribute) override these. -->
<style>
.dialog h3 {
  font-size: 0.74rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--muted);
  margin: 18px 0 8px;
}

.dialog input {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 7px;
  color: var(--text);
  padding: 6px 6px;
  font-size: 0.85rem;
}

.dialog input:focus {
  outline: none;
  border-color: var(--accent);
}

.dialog button {
  background: var(--surface-raised);
  color: var(--text);
  border: 1px solid transparent;
  border-radius: 7px;
  padding: 6px 12px;
  font-size: 0.82rem;
  cursor: pointer;
}

.dialog button:hover {
  border-color: var(--line-bright);
}

.dialog button:disabled {
  opacity: 0.5;
  cursor: default;
}

.dialog button:disabled:hover {
  border-color: transparent;
}

.dialog button.primary {
  background: var(--accent);
  color: #fff;
}

.dialog button.primary:hover {
  background: var(--accent-bright);
}

/* Small borderless buttons, e.g. the close (x) buttons. */
.dialog .icon {
  background: none;
  border: none;
  color: var(--muted);
  cursor: pointer;
  padding: 4px 6px;
  border-radius: 6px;
  font-size: 0.9rem;
}

.dialog .icon:hover {
  background: var(--surface-raised);
  color: var(--text);
}

/* E.g. the Close button while a native picker is open -- grey it out rather
   than leaving a live-looking button that does nothing. */
.dialog .icon:disabled {
  color: var(--line-bright);
  cursor: default;
}

.dialog .icon:disabled:hover {
  background: none;
  color: var(--line-bright);
}

.dialog .note {
  color: var(--muted);
  font-size: 0.78rem;
  margin: 8px 0 0;
}

/* A chosen file or folder shown in a box, with buttons below it. */
.dialog .picked {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.dialog .current {
  margin: 0;
  font-size: 0.82rem;
  color: var(--text);
  word-break: break-all;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 8px 10px;
}

.dialog .picked-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.dialog .check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.82rem;
  color: var(--muted);
}

.dialog .check input {
  padding: 0;
}
</style>
