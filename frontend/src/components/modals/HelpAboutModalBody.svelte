<script lang="ts">
  import { onMount } from "svelte";
  import * as PlatformService from "../../../bindings/TcNo-Acc-Switcher/internal/platform/platformservice.js";
  import { openExternalUrl } from "../../lib/openExternalUrl";
  import { t } from "../../stores/i18n";
  import { checkForUpdatesManually } from "../../lib/checkForUpdates";

  const REPO_URL = "https://github.com/haykeybtw/umbrelladev-switcher";
  const ISSUES_URL = REPO_URL + "/issues";
  const DISCLAIMER_URL = REPO_URL + "/blob/master/DISCLAIMER.md";
  const NOTICE_URL = REPO_URL + "/blob/master/NOTICE";
  const OPEN_SOURCE_LICENSES_URL = REPO_URL + "/blob/master/OPEN_SOURCE_LICENSES.txt";

  let currentVersion = "0.0.0";

  onMount(() => {
    void PlatformService.GetAppVersion()
      .then((v) => {
        currentVersion = v || "0.0.0";
      })
      .catch(() => {
        currentVersion = "0.0.0";
      });
  });

  function openExternal(url: string, e: MouseEvent): void {
    e.preventDefault();
    void openExternalUrl(url);
  }

  async function onVersionClick(): Promise<void> {
    await checkForUpdatesManually();
  }
</script>

<div class="about-modal">
  <div class="imgDiv">
    <a href={REPO_URL} on:click={(e) => openExternal(REPO_URL, e)}>
      <img width="100" src="img/umbrella500.png" draggable="false" alt="" />
    </a>
  </div>
  <div class="rightContent">
    <h2>UMBRELLADEV</h2>
    <div class="linksList">
      <a href={REPO_URL} on:click={(e) => openExternal(REPO_URL, e)}>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="modalIcoGitHub">
          <use href="img/icons/ico_github.svg#icoGitHub"></use>
        </svg>
        {$t("Modal_Info_ViewGitHub")}
      </a>
      <a href={ISSUES_URL} on:click={(e) => openExternal(ISSUES_URL, e)}>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="modalIcoGitHub">
          <use href="img/icons/ico_github.svg#icoGitHub"></use>
        </svg>
        {$t("Modal_Info_BugReport")}
      </a>
      <a href={DISCLAIMER_URL} on:click={(e) => openExternal(DISCLAIMER_URL, e)}>
        <svg viewBox="0 0 2084 2084" aria-hidden="true" class="modalIcoDoc">
          <use href="img/icons/ico_doc.svg#icoDoc"></use>
        </svg>
        {$t("Modal_Info_Disclaimer")}
      </a>
      <a href={OPEN_SOURCE_LICENSES_URL} on:click={(e) => openExternal(OPEN_SOURCE_LICENSES_URL, e)}>
        <svg viewBox="0 0 2084 2084" aria-hidden="true" class="modalIcoDoc">
          <use href="img/icons/ico_doc.svg#icoDoc"></use>
        </svg>
        Open source licenses
      </a>
    </div>
    <!-- GPL-3.0 section 5(d): the program has to show its legal notices. -->
    <p class="umb-credit">
      Free software under the <a href={NOTICE_URL} on:click={(e) => openExternal(NOTICE_URL, e)}>GNU GPL v3</a>,
      with no warranty. Contains code from TcNo Account Switcher.
    </p>
  </div>
</div>
<div class="versionIdentifier">
  <span>{$t("Modal_Info_Version")}: <button type="button" class="fancyLink version-link" on:click={() => void onVersionClick()}>{currentVersion}</button></span>
</div>

<style lang="scss">
  .about-modal {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: flex-start;
  }

  .imgDiv {
    flex: 0 0 auto;
  }

  .imgDiv img {
    display: block;
    border-radius: 4px;
  }

  .rightContent {
    flex: 1 1 200px;
    min-width: 0;
  }

  .rightContent h2 {
    margin: 0 0 0.5rem;
    font-size: 1.25rem;
  }

  .rightContent p {
    margin: 0 0 0.75rem;
  }

  .linksList {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }

  .linksList svg {
    flex-shrink: 0;
    margin-right: 0.25rem;
    width: 1.5rem;
    height: 1.5rem;

    use {
      fill: var(--whiteSecondary);
    }
  }

  .versionIdentifier {
    margin-top: 0.75rem;
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-bar-bg);
    font-size: 0.85rem;
    opacity: 0.85;
  }

  .version-link {
    text-decoration: underline;
  }
</style>
