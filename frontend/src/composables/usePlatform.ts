import { ref, type Ref } from "vue";
import { System } from "@wailsio/runtime";

/** A desktop OS whose window the page draws its own title bar for. */
export type Platform = "windows" | "linux" | "mac";

/** The event Wails fires once it has injected `window._wails.environment`. */
const configReadyEvent = "wails:runtime-config-ready";

const platform = ref<Platform | null>(null);
let started = false;

function detect(): boolean {
  if (System.IsWindows()) {
    platform.value = "windows";
  } else if (System.IsMac()) {
    platform.value = "mac";
  } else if (System.IsLinux()) {
    platform.value = "linux";
  } else {
    return false;
  }
  return true;
}

/**
 * The desktop OS the app's window is on, or null where there is no window to
 * decorate: the server build (opened in a browser) and Android/iOS. Only
 * desktop windows get Wails' environment, so its absence means "no title bar".
 *
 * The environment is normally there before the app runs, but Wails only
 * promises it by the time it fires its config-ready event, so check again then.
 */
export function usePlatform(): Ref<Platform | null> {
  if (!started) {
    started = true;
    if (!detect()) {
      window.addEventListener(configReadyEvent, detect, { once: true });
    }
  }
  return platform;
}
