<script lang="ts">
  // The ev4 menu's search: a 20px square with a magnifier that slides out to a
  // field when clicked. Typing hands the text to the app's search overlay
  // (accounts, platforms, games and commands), which is where results show.
  import { tick } from "svelte";
  import { route } from "../stores/nav";
  import { t } from "../stores/i18n";
  import { openSearchOverlay } from "../stores/searchOverlay";

  let open = false;
  let text = "";
  let input: HTMLInputElement | null = null;

  async function expand(): Promise<void> {
    if (open) return;
    open = true;
    await tick();
    input?.focus();
  }

  function collapse(): void {
    if (!text) open = false;
  }

  function hand(value: string): void {
    const q = value;
    text = "";
    open = false;
    input?.blur();
    // The overlay lives on Home and on the account lists.
    if ($route.page !== "home" && $route.page !== "platform") {
      route.set({ page: "home" });
      setTimeout(() => openSearchOverlay(q), 60);
      return;
    }
    openSearchOverlay(q);
  }

  function onInput(): void {
    if (text.length > 0) hand(text);
  }

  function onKey(e: KeyboardEvent): void {
    if (e.key === "Escape") {
      text = "";
      open = false;
      input?.blur();
      e.stopPropagation();
    } else if (e.key === "Enter") {
      hand(text);
      e.preventDefault();
    }
  }
</script>

<div class="umb-search">
  <!-- svelte-ignore a11y-click-events-have-key-events a11y-no-static-element-interactions -->
  <div class="umb-search__box" class:is-open={open} on:click={() => void expand()}>
    <input
      bind:this={input}
      bind:value={text}
      class="umb-search__input"
      type="text"
      tabindex={open ? 0 : -1}
      placeholder={$t("Filter_Search")}
      aria-label={$t("Filter_Search")}
      on:input={onInput}
      on:keydown={onKey}
      on:blur={collapse}
    />
    <button
      type="button"
      class="umb-search__icon"
      aria-label={$t("Filter_Search")}
      tabindex={open ? -1 : 0}
      on:click|stopPropagation={() => (open ? hand(text) : void expand())}
    >
      <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="6.5" /><path d="m20 20-4-4" /></svg>
    </button>
  </div>
</div>

<style>
  .umb-search__icon {
    padding: 0;
    min-height: 0;
    border: 0;
    background: transparent;
    box-shadow: none;
    cursor: pointer;
  }
  .umb-search__icon:hover { background: transparent; }
</style>
