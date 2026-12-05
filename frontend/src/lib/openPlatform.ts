import { get } from "svelte/store";
import * as PlatformService from "../../bindings/TcNo-Acc-Switcher/internal/platform/platformservice.js";
import { route } from "../stores/nav";
import { t } from "../stores/i18n";
import { openFolderPicker } from "../stores/modal";
import { pushToast } from "../stores/toast";

let busy = false;

/**
 * Opens a platform's account list from anywhere (the title bar tabs), with the
 * same steps as a click on its Home tile: resolve the executable, ask for it
 * when it cannot be found, then navigate.
 */
export async function openPlatformByName(name: string): Promise<void> {
  const current = get(route);
  if (busy || (current.page === "platform" && current.platformName === name)) return;
  busy = true;
  const tr = get(t);
  try {
    const r = await PlatformService.ResolvePlatformLaunch(name);
    if (r.ok) {
      if (r.foundViaShortcut) {
        pushToast({ type: "success", title: "", message: tr("Toast_FoundExeViaShortcut"), duration: 30000 });
      }
      route.set({ page: "platform", platformName: name });
      return;
    }
    if (r.needsManualLocate) {
      const picked = await openFolderPicker({
        title: tr("Modal_Title_LocatePlatform", { platform: name }),
        body: `<p>${tr("Modal_LocatePlatform", { platformExe: r.soughtExeName })}</p>`,
        initialPath: r.initialPath ?? "",
        dirsOnly: false,
        soughtFilename: r.soughtExeName,
        positiveLabel: tr("Modal_Button_Select"),
      });
      if (picked) {
        await PlatformService.ConfirmPlatformExePath(name, picked);
        route.set({ page: "platform", platformName: name });
      }
    }
  } catch (e) {
    pushToast({ type: "error", title: "", message: e instanceof Error ? e.message : String(e) });
  } finally {
    busy = false;
  }
}
