// Browser version of the flashcards TUI. Cards come pre-rendered from
// cards.js (built by `go run ./cmd/buildweb`), so this file only handles
// state, keys, and clicks.
//
// Keys match the terminal app:
//   study: space/enter show answer, then next · n/p next/prev · s shuffle · - decks
//   menu:  j/k move · space/x toggle · o only this · a all/none · enter study · esc/- cancel
// Add ?shuffle=0 to the URL to study in file order.
"use strict";

(() => {
  const data = window.FLASHCARDS || { cards: [], decks: [] };
  const $ = (id) => document.getElementById(id);

  const state = {
    all: data.cards,      // every card, in file order
    decks: data.decks,    // sorted deck names
    selected: new Set(data.decks),
    shuffle: new URLSearchParams(location.search).get("shuffle") !== "0",
    cards: [],            // cards from the selected decks, in study order
    idx: 0,
    revealed: false,
    menu: null,           // { cursor, checked: Set, error } while the deck menu is open
  };

  const counts = {};
  for (const c of state.all) counts[c.deck] = (counts[c.deck] || 0) + 1;

  function shuffle(arr) {
    for (let i = arr.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [arr[i], arr[j]] = [arr[j], arr[i]];
    }
  }

  // Make `selected` the decks being studied and start from the first card.
  // Returns false, changing nothing, if the selection has no cards.
  function applySelection(selected) {
    const picked = state.all.filter((c) => selected.has(c.deck));
    if (picked.length === 0) return false;
    if (state.shuffle) shuffle(picked);
    state.selected = selected;
    state.cards = picked;
    state.idx = 0;
    state.revealed = false;
    return true;
  }

  function move(delta) {
    const n = state.cards.length;
    state.idx = (state.idx + delta + n) % n;
    state.revealed = false;
  }

  // --- Study view actions ---------------------------------------------------

  function revealOrNext() {
    if (!state.revealed) state.revealed = true;
    else move(1);
  }

  function reshuffle() {
    shuffle(state.cards);
    state.idx = 0;
    state.revealed = false;
  }

  function openMenu() {
    const current = state.cards[state.idx].deck;
    state.menu = {
      cursor: Math.max(0, state.decks.indexOf(current)),
      checked: new Set(state.selected),
      error: false,
    };
  }

  // --- Deck menu actions ----------------------------------------------------

  function menuMove(delta) {
    const m = state.menu, n = state.decks.length;
    m.cursor = (m.cursor + delta + n) % n;
  }

  function menuToggle(i = state.menu.cursor) {
    const d = state.decks[i], checked = state.menu.checked;
    if (checked.has(d)) checked.delete(d);
    else checked.add(d);
  }

  function menuAllNone() {
    const m = state.menu;
    const all = state.decks.every((d) => m.checked.has(d));
    m.checked = all ? new Set() : new Set(state.decks);
  }

  function menuOnly() {
    state.menu.checked = new Set([state.decks[state.menu.cursor]]);
  }

  function menuConfirm() {
    if (!applySelection(state.menu.checked)) {
      state.menu.error = true;
      return;
    }
    state.menu = null;
  }

  function menuCancel() {
    state.menu = null;
  }

  // --- Rendering ------------------------------------------------------------

  function render() {
    const inMenu = state.menu !== null;
    $("study").hidden = inMenu;
    $("menu").hidden = !inMenu;
    if (inMenu) renderMenu();
    else renderStudy();
  }

  function renderStudy() {
    const c = state.cards[state.idx];
    let header = `Card ${state.idx + 1}/${state.cards.length}  ·  ${c.deck}`;
    if (state.selected.size < state.decks.length) {
      header += `  ·  ${state.selected.size} of ${state.decks.length} decks`;
    }
    $("header").textContent = header;

    // Card HTML is generated at build time from your own decks, with prose
    // escaped and code highlighted by Chroma.
    $("question").innerHTML = c.q;
    $("answer").innerHTML = state.revealed ? c.a : "";
    $("answer").hidden = !state.revealed;

    $("btn-reveal").textContent = state.revealed ? "Next card" : "Show answer";
    $("study-hint").textContent =
      (state.revealed ? "space: next card" : "space: show answer") +
      "  ·  n/p: next/prev  ·  s: shuffle  ·  -: decks";
  }

  function renderMenu() {
    const m = state.menu;
    const list = $("deck-list");
    list.replaceChildren(
      ...state.decks.map((d, i) => {
        const li = document.createElement("li");
        li.setAttribute("role", "option");
        li.setAttribute("aria-selected", m.checked.has(d));
        if (i === m.cursor) li.className = "cursor";

        const box = document.createElement("input");
        box.type = "checkbox";
        box.checked = m.checked.has(d);
        box.tabIndex = -1;
        box.style.pointerEvents = "none"; // the whole row handles clicks

        const name = document.createElement("span");
        name.textContent = d;
        const count = document.createElement("span");
        count.className = "count";
        count.textContent = `(${counts[d]})`;

        li.append(box, name, count);
        li.addEventListener("click", () => {
          m.cursor = i;
          m.error = false;
          menuToggle(i);
          render();
        });
        return li;
      }),
    );
    $("menu-error").hidden = !m.error;
    list.querySelector(".cursor")?.scrollIntoView({ block: "nearest" });
  }

  // --- Input ----------------------------------------------------------------

  const studyKeys = {
    " ": revealOrNext,
    Enter: revealOrNext,
    n: () => move(1),
    p: () => move(-1),
    s: reshuffle,
    "-": openMenu,
  };

  const menuKeys = {
    j: () => menuMove(1),
    ArrowDown: () => menuMove(1),
    k: () => menuMove(-1),
    ArrowUp: () => menuMove(-1),
    " ": () => menuToggle(),
    x: () => menuToggle(),
    o: menuOnly,
    a: menuAllNone,
    Enter: menuConfirm,
    Escape: menuCancel,
    "-": menuCancel,
  };

  document.addEventListener("keydown", (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return; // leave browser shortcuts alone
    const keys = state.menu ? menuKeys : studyKeys;
    const action = keys[e.key];
    if (!action) return;
    e.preventDefault();
    if (state.menu) state.menu.error = false;
    action();
    render();
  });

  function onClick(id, action) {
    $(id).addEventListener("click", (e) => {
      action();
      render();
      // Drop focus so a later space/enter goes to the app's own keys
      // instead of clicking this button again.
      e.currentTarget.blur();
    });
  }

  onClick("btn-prev", () => move(-1));
  onClick("btn-next", () => move(1));
  onClick("btn-reveal", revealOrNext);
  onClick("btn-shuffle", reshuffle);
  onClick("btn-decks", openMenu);
  onClick("btn-all", () => { state.menu.error = false; menuAllNone(); });
  onClick("btn-cancel", menuCancel);
  onClick("btn-study", menuConfirm);

  // Clicking the card reveals the answer (but doesn't skip ahead, so you
  // can still select text in an answer).
  $("card").addEventListener("click", () => {
    if (!state.revealed && !window.getSelection()?.toString()) {
      state.revealed = true;
      render();
    }
  });

  // --- Start ----------------------------------------------------------------

  if (!applySelection(state.selected)) {
    document.querySelector("main").textContent =
      "No cards found. Build the site with: go run ./cmd/buildweb";
    return;
  }
  render();
})();
