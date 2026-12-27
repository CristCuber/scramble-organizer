import { WrongSecretError, cleanWords, listSets, newLock, parsePasscodes, randomWords, seal, unseal } from "./core.js";

const BOX = "scramble-checklist.box"; // the encrypted list
const FAILS = "scramble-checklist.fails"; // wrong PINs in a row: { count, until }
const PIN_LENGTH = 6;

const app = document.getElementById("app");

// Secrets live in data, lock and sets only while the checklist is unlocked.
let data = null; // { competition, rounds, done, words }
let lock = null; // the key made from the PIN
let sets = [];
let fileText = ""; // a delegate's file waiting for its words
let ui = {};

const box = () => localStorage.getItem(BOX);

// go shows another screen and forgets the state of the one before.
function go(screen, more = {}) {
  ui = { screen, day: ui.day || 0, pin: "", firstPin: "", error: "", typed: "", sheet: "", ...more };
  draw();
}

function open(newData, newKey) {
  data = newData;
  lock = newKey;
  sets = listSets(data);
  const next = nextSet();
  go("list", { day: next ? days().indexOf(next.round.date) : days().length - 1 });
  if (document.hidden) lockNow(); // the phone was put away while the key was being made
}

function forget() {
  data = lock = null;
  sets = [];
  fileText = "";
}

// ---- Saving ----

let saving = Promise.resolve();
let generation = 0; // raised by wipe, so that a save already under way cannot bring the list back

function save() {
  const [key, copy, started] = [lock, structuredClone(data), generation];
  saving = saving.catch(() => {}).then(async () => { // one failed save must not stop the next
    const sealed = await seal(key, copy);
    if (started === generation) localStorage.setItem(BOX, sealed);
  });
  saving.catch(() => { ui.error = "This phone could not save the list. Ticks may be lost when you close it."; draw(); });
  return saving;
}

function wipe() {
  generation++;
  localStorage.removeItem(BOX);
  localStorage.removeItem(FAILS);
  forget();
  go("start");
}

// ---- Checklist helpers ----

const days = () => [...new Set(data.rounds.map((r) => r.date))];
const isDone = (set) => data.done.includes(set.id);
const nextSet = () => sets.find((s) => !isDone(s));
const fullName = (s) => `${s.round.event} Round ${s.round.round} ${s.name}`;

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false; // the code is on the screen to type
  }
}

// ---- Views. Names and codes come from pasted text, so every one goes through esc ----

const esc = (text) => String(text).replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);
const button = (action, label, cls = "main", more = "") => `<button type="button" class="${cls}" data-a="${action}" ${more}>${label}</button>`;
const error = () => `<p class="error" role="alert">${esc(ui.error)}</p>`;
const page = (title, text, rest, cls = "") => `<div class="page ${cls}"><h1>${title}</h1><p>${text}</p>${rest}</div>`;

function pinPad(title, text, rest = "") {
  const dots = Array.from({ length: PIN_LENGTH }, (_, i) => `<i class="${i < ui.pin.length ? "full" : ""}"></i>`).join("");
  const off = ui.busy || (ui.screen === "locked" && waitSeconds()) ? "disabled" : "";
  const digit = (n) => button("digit", n, "", `data-n="${n}" ${off}`);
  return page(title, text, `<div class="dots" role="img" aria-label="${ui.pin.length} of ${PIN_LENGTH} digits">${dots}</div>${error()}
    <div class="pad">${[1, 2, 3, 4, 5, 6, 7, 8, 9].map(digit).join("")}<span></span>${digit(0)}${button("erase", "Delete", "erase", off)}</div>${rest}`);
}

function listView() {
  const date = days()[ui.day];
  const today = sets.filter((s) => s.round.date === date);
  const next = nextSet();
  const manyVenues = new Set(data.rounds.map((r) => r.venue)).size > 1;

  const rounds = data.rounds.map((r, i) => {
    if (r.date !== date) return "";
    const buttons = sets.filter((s) => s.r === i).map((s) => {
      const done = isDone(s);
      const cls = done ? "done" : s === next && !ui.takeOver ? "next" : "";
      return button("set", (done ? "✓ " : "") + esc(s.name.replace(/^Set /, "")), cls, `data-n="${s.id}" aria-label="${esc(fullName(s))}${done ? ", opened" : ""}"`);
    }).join("");
    return `<section class="round"><h2>${esc(r.event)} · Round ${esc(r.round)}</h2><small>${esc(r.time)} · ${esc(manyVenues ? `${r.venue} · ${r.room}` : r.room)}</small><div class="sets">${buttons}</div></section>`;
  }).join("");

  return `<header class="head">
      <div class="title"><div><h1>${esc(data.competition)}</h1><span>${today.filter(isDone).length} of ${today.length} opened</span></div>${button("menu", "⋯", "more", 'aria-label="More actions"')}</div>
      ${days().length > 1 ? `<div class="days">${days().map((d, i) => button("day", `Day ${i + 1}`, "", `data-n="${i}" aria-pressed="${i === ui.day}"`)).join("")}</div>` : ""}
    </header>
    ${ui.takeOver ? `<div class="tip"><div>Tap the last set that was opened</div>${button("cancelTakeOver", "Cancel", "")}</div>` : ""}
    <div class="rounds">${rounds}</div>${barView()}${sheetView()}`;
}

function barView() {
  if (ui.error) return `<div class="bar bad" role="alert">${esc(ui.error)}</div>`;
  if (ui.message) return `<div class="bar" role="status"><p><span>${esc(ui.message)}</span>${button("undo", "Undo", "")}</p></div>`;
  if (ui.last === undefined) return "";
  const s = sets[ui.last];
  if (!s.code) return `<div class="bar bad" role="alert">There is no passcode for ${esc(fullName(s))} in the list.</div>`;
  return `<div class="bar ${ui.copied ? "" : "bad"}" role="status"><small>${ui.copied ? "Copied" : "Copy was blocked, type this"}: ${esc(fullName(s))}</small>
    <p><code>${esc(s.code)}</code>${button("large", "Large", "")}${ui.before ? button("undo", "Undo", "") : ""}</p></div>`;
}

function sheetView() {
  if (ui.sheet === "menu") {
    return `<div class="shade"><div class="sheet" role="dialog" aria-label="More actions"><h2>More</h2>
      ${button("takeOver", "Take over a shift", "second")}${button("send", "Send to a delegate", "second")}${button("lock", "Lock now", "second")}
      ${button("askWipe", "Delete all passcodes", "second")}${button("closeSheet", "Close")}</div></div>`;
  }
  if (ui.sheet === "wipe") {
    return `<div class="shade"><div class="sheet" role="alertdialog" aria-label="Delete all passcodes"><h2>Delete all passcodes?</h2>
      <p>They are removed from this phone only. Other delegates must delete theirs. This cannot be undone.</p>
      ${button("wipe", "Delete from this phone", "main danger")}${button("closeSheet", "Keep", "second")}</div></div>`;
  }
  return "";
}

const views = {
  start: () => page("No passcodes on this phone", "Passcodes stay on this phone. This page never sends them anywhere.",
    `${navigator.standalone === false ? '<p class="note">First add this page to your Home Screen: tap Share (it may be in the menu beside the address), then “Add to Home Screen” (it may be under View More). Open it from there: passcodes pasted here will not be in that copy.</p>' : ""}
     ${error()}${button("paste", "Paste from Mac")}${button("receive", "Open a file from a delegate", "second")}<p id="offline"></p>`),

  paste: () => page("Paste the passcodes", "Touch and hold the box, then tap Paste.",
    `<textarea id="pasteBox" rows="5" aria-label="Passcode list" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"></textarea>${error()}${button("home", "Cancel", "second")}`),

  receive: () => page("Open the passcode file", "Choose the file, then type the 4 words the other delegate tells you.",
    `<label class="file">${esc(ui.fileName || "Choose file")}<input type="file" id="file" accept=".txt,text/plain"></label>
     <label>The 4 words<input type="text" id="words" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false"></label>
     ${error()}${button("openFile", ui.busy ? "Opening…" : "Unlock file", "main", ui.busy ? "disabled" : "")}${button("home", "Cancel", "second")}`),

  setPin: () => pinPad(ui.firstPin ? "Enter the PIN again" : "Set a PIN",
    ui.firstPin ? "To make sure there is no typing mistake." : "6 digits. You need it each time you open the checklist.",
    button("home", "Cancel", "link")),

  locked: () => pinPad("Enter your PIN", "The passcodes are locked.", button("askWipe", "Forgot the PIN?", "link")) + sheetView(),

  list: listView,

  large: () => {
    const s = sets[ui.last];
    const parts = s.code.match(/.{1,4}/g);
    return page(esc(s.round.event), `Round ${esc(s.round.round)} · ${esc(s.name)}`,
      `<code aria-label="${esc(s.code)}">${parts.map((p) => `<span>${esc(p)}</span>`).join("")}</code>${button("back", "Done", "second")}`, "large");
  },

  send: () => page("Send to a delegate", "Share the locked file, then say these words in person. Do not send them with the file.",
    `<div class="words">${esc(data.words)}</div><p>The words stay the same until you delete the passcodes.</p>${error()}
     ${button("share", ui.file ? "Share file" : "Locking the file…", "main", ui.file ? "" : "disabled")}${button("back", "Back to checklist", "second")}`),
};

function draw() {
  const focus = document.activeElement?.dataset;
  const top = app.querySelector(".rounds")?.scrollTop;
  app.innerHTML = views[ui.screen]();
  const rounds = app.querySelector(".rounds");
  if (rounds && top) rounds.scrollTop = top;
  const words = document.getElementById("words");
  if (words) words.value = ui.typed;
  if (focus?.a) app.querySelector(`[data-a="${focus.a}"]${focus.n ? `[data-n="${focus.n}"]` : ""}`)?.focus({ preventScroll: true });
  if (ui.screen === "start") showOffline();
}

// ---- Getting a list ----

// receive takes a list from the Mac or a delegate, and asks for a PIN before it is stored.
function receive(newData) {
  data = newData;
  go("setPin");
}

function readList(text) {
  try {
    receive(parsePasscodes(text));
  } catch (e) {
    go("paste", { error: e.message });
  }
}

async function openFile() {
  if (!fileText) { ui.error = "Choose the file first."; return draw(); }
  if (!cleanWords(ui.typed)) { ui.error = "Type the 4 words first."; return draw(); }
  Object.assign(ui, { busy: true, error: "" });
  draw();
  try {
    const { data: received } = await unseal(fileText, cleanWords(ui.typed));
    fileText = "";
    receive(received);
  } catch (e) {
    Object.assign(ui, { busy: false, error: e instanceof WrongSecretError ? "The words do not fit this file." : e.message });
    draw();
  }
}

async function prepareFile() {
  if (!data.words) {
    data.words = randomWords();
    save();
  }
  go("send");
  const screen = ui;
  const { competition, rounds, done, words } = data;
  const text = await seal(await newLock(words), { competition, rounds, done });
  if (ui !== screen) return; // left the screen meanwhile
  ui.file = new File([text], `${competition.replace(/[^\p{L}\p{N} ._-]/gu, "")} - locked passcodes.txt`, { type: "text/plain" });
  draw();
}

async function share(file) {
  if (navigator.canShare?.({ files: [file] })) {
    try {
      await navigator.share({ files: [file] });
      return;
    } catch (e) {
      if (e.name === "AbortError") return; // closed the share menu
    }
  }
  const link = Object.assign(document.createElement("a"), { href: URL.createObjectURL(file), download: file.name });
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60000);
}

// ---- PIN ----

const fails = () => JSON.parse(localStorage.getItem(FAILS) || '{"count":0,"until":0}');
const waitSeconds = () => Math.max(0, Math.ceil((fails().until - Date.now()) / 1000));

async function digit(n) {
  if (ui.busy || (ui.screen === "locked" && waitSeconds()) || ui.pin.length >= PIN_LENGTH) return;
  ui.pin += n;
  ui.error = "";
  if (ui.pin.length < PIN_LENGTH) return draw();

  if (ui.screen === "setPin" && !ui.firstPin) return go("setPin", { firstPin: ui.pin });
  if (ui.screen === "setPin" && ui.pin !== ui.firstPin) return go("setPin", { error: "The two PINs were different. Start again." });

  ui.busy = true;
  draw();
  if (ui.screen === "setPin") {
    try {
      lock = await newLock(ui.pin);
      await save();
      localStorage.removeItem(FAILS);
      navigator.storage?.persist?.(); // ask the browser not to clear the list by itself
      open(data, lock);
    } catch {
      lock = null;
      go("setPin", { error: "This phone could not save the list. Turn off private browsing, then try again." });
    }
    return;
  }

  try {
    const { lock: key, data: unlocked } = await unseal(box(), ui.pin);
    localStorage.removeItem(FAILS);
    open(unlocked, key);
  } catch (e) {
    if (!(e instanceof WrongSecretError)) return go("locked", { error: "The stored list is damaged. Delete it, then paste it again." });
    // After 5 wrong PINs, wait 30 seconds, and twice as long after each further one.
    const count = fails().count + 1;
    const wait = count < 5 ? 0 : Math.min(900, 30 * 2 ** (count - 5));
    localStorage.setItem(FAILS, JSON.stringify({ count, until: Date.now() + wait * 1000 }));
    showLocked("Wrong PIN.");
  }
}

function showLocked(message = "") {
  const wait = waitSeconds();
  go("locked", { error: wait ? `Too many wrong PINs. Try again in ${wait} seconds.` : message });
  if (wait) setTimeout(() => { if (ui.screen === "locked" && !ui.busy && !ui.sheet && !ui.pin) showLocked(); }, 1000);
}

function lockNow() {
  if (!lock || !box()) return;
  forget();
  showLocked();
}

document.addEventListener("visibilitychange", () => { if (document.hidden) lockNow(); });

// ---- Actions ----

const actions = {
  home() { forget(); go("start"); },
  back() { go("list", { last: ui.last, copied: ui.copied }); },
  async paste() {
    let text;
    try {
      text = await navigator.clipboard.readText();
    } catch {
      return go("paste"); // not allowed: paste by hand
    }
    readList(text);
  },
  receive() { go("receive"); },
  openFile,
  digit,
  erase() { ui.pin = ui.pin.slice(0, -1); draw(); },
  day(n) { ui.day = n; draw(); app.querySelector(".rounds").scrollTop = 0; },

  async set(n) {
    const s = sets[n];
    const before = [...data.done];
    if (ui.takeOver) {
      data.done = [...new Set([...before, ...sets.slice(0, n + 1).map((x) => x.id)])];
      go("list", { before, message: `Opened up to ${fullName(s)}` });
      return save();
    }
    if (!s.code) return go("list", { last: n });
    const copied = await copy(s.code);
    if (!data) return; // locked while copying
    const isNew = !isDone(s);
    if (isNew) data.done.push(n);
    go("list", { last: n, copied, before: isNew ? before : null });
    if (isNew) save();
  },
  undo() { data.done = ui.before; go("list"); save(); },
  large() { go("large", { last: ui.last, copied: ui.copied }); },

  menu() { ui.sheet = "menu"; draw(); },
  closeSheet() {
    if (ui.screen === "locked") return showLocked();
    ui.sheet = "";
    draw();
  },
  takeOver() { go("list", { takeOver: true }); },
  cancelTakeOver() { go("list"); },
  send: prepareFile,
  share() { share(ui.file); },
  lock: lockNow,
  askWipe() { ui.sheet = "wipe"; draw(); },
  wipe,
};

app.addEventListener("click", (e) => {
  const target = e.target.closest("button[data-a]");
  if (target) actions[target.dataset.a](Number(target.dataset.n));
});

app.addEventListener("input", (e) => {
  if (e.target.id === "words") ui.typed = e.target.value;
  if (e.target.id === "pasteBox") readList(e.target.value);
});

app.addEventListener("change", async (e) => {
  if (e.target.id !== "file" || !e.target.files[0]) return;
  const file = e.target.files[0];
  fileText = await file.text();
  ui.fileName = file.name;
  ui.error = "";
  draw();
});

document.addEventListener("keydown", (e) => {
  if (!["setPin", "locked"].includes(ui.screen) || ui.sheet || e.metaKey || e.ctrlKey || e.altKey) return;
  if (/^\d$/.test(e.key)) digit(Number(e.key));
  if (e.key === "Backspace" && !ui.busy) actions.erase();
});

// ---- Offline copy ----

async function showOffline() {
  if (!("serviceWorker" in navigator)) return;
  await navigator.serviceWorker.ready;
  const line = document.getElementById("offline");
  if (line) line.textContent = "Ready to use without internet.";
}

if (window.top !== window.self) {
  app.textContent = "Open this page by itself, not inside another page.";
} else {
  navigator.serviceWorker?.register("sw.js").catch(() => {}); // the page still works online
  if (box()) showLocked();
  else go("start");
}
