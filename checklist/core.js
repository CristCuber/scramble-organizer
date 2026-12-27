// The checklist's logic without any page code, so that Node can test it.
import { WORDS } from "./words.js";

const HEADER = /^Scramble checklist v1: (.*)$/;
const PLACE = /^(\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}) \| ([^|]*) \| ([^|]*)$/;
const SET = /^(.+) Round (\d+) (Set [A-Z]|Attempt \d+):(.*)$/;

// parsePasscodes reads the text that Scramble Organizer copies (Result.Passcodes in organizer.go).
// It throws an Error whose message can be shown to the user.
export function parsePasscodes(text) {
  const lines = text.split(/\r?\n/).map((line) => line.trim()).filter(Boolean);
  const header = lines.length && lines[0].match(HEADER);
  if (!header) {
    throw new Error("This is not a passcode list. On the Mac, click “Copy passcodes” in Scramble Organizer, then paste again.");
  }

  const rounds = [];
  let place = null;
  for (const line of lines.slice(1)) {
    const p = line.match(PLACE);
    if (p) {
      place = { date: p[1], time: p[2], venue: p[3].trim(), room: p[4].trim() };
      rounds.push({ ...place, event: "", round: 0, sets: [] });
      continue;
    }
    const s = line.match(SET);
    if (!s || !place) {
      throw new Error("The passcode list is damaged. Copy it again on the Mac.");
    }
    const round = rounds[rounds.length - 1];
    round.event = s[1];
    round.round = Number(s[2]);
    round.sets.push({ name: s[3], code: s[4].trim() });
  }
  if (!rounds.length || rounds.some((r) => !r.sets.length)) {
    throw new Error("The passcode list is incomplete. Copy it again on the Mac.");
  }
  return { competition: header[1], rounds, done: [] };
}

// listSets numbers every set in schedule order. The numbers are what data.done holds.
export function listSets(data) {
  return data.rounds.flatMap((round, r) => round.sets.map((set) => ({ ...set, r, round })))
    .map((set, id) => ({ ...set, id }));
}

// ---- Encryption: AES-256-GCM with a key made from the PIN or the words ----

const ITERATIONS = 600000;
const MAX_ITERATIONS = 5000000; // a crafted file must not freeze the phone

const toBase64 = (bytes) => btoa(Array.from(bytes, (b) => String.fromCharCode(b)).join(""));
const fromBase64 = (text) => Uint8Array.from(atob(text), (c) => c.charCodeAt(0));

async function deriveKey(secret, salt, iterations) {
  const material = await crypto.subtle.importKey("raw", new TextEncoder().encode(secret), "PBKDF2", false, ["deriveKey"]);
  return crypto.subtle.deriveKey(
    { name: "PBKDF2", hash: "SHA-256", salt, iterations },
    material,
    { name: "AES-GCM", length: 256 },
    false,
    ["encrypt", "decrypt"],
  );
}

// newLock makes a fresh key from secret. Keep it to seal again without asking for the secret.
export async function newLock(secret) {
  const salt = crypto.getRandomValues(new Uint8Array(16));
  return { key: await deriveKey(secret, salt, ITERATIONS), salt, iterations: ITERATIONS };
}

export async function seal(lock, data) {
  const iv = crypto.getRandomValues(new Uint8Array(12)); // must be new for every seal
  const bytes = await crypto.subtle.encrypt({ name: "AES-GCM", iv }, lock.key, new TextEncoder().encode(JSON.stringify(data)));
  return JSON.stringify({
    scrambleChecklist: 1,
    iterations: lock.iterations,
    salt: toBase64(lock.salt),
    iv: toBase64(iv),
    data: toBase64(new Uint8Array(bytes)),
  });
}

export class WrongSecretError extends Error {}

// unseal returns { lock, data }, or throws WrongSecretError when secret does not fit.
export async function unseal(text, secret) {
  let box, salt, iv, bytes;
  try {
    box = JSON.parse(text);
    if (box.scrambleChecklist !== 1 || !Number.isInteger(box.iterations) || box.iterations < 1 || box.iterations > MAX_ITERATIONS) throw 0;
    [salt, iv, bytes] = [box.salt, box.iv, box.data].map(fromBase64);
  } catch {
    throw new Error("This is not a passcode file from the checklist.");
  }
  const lock = { key: await deriveKey(secret, salt, box.iterations), salt, iterations: box.iterations };
  let plain;
  try {
    plain = await crypto.subtle.decrypt({ name: "AES-GCM", iv }, lock.key, bytes);
  } catch {
    throw new WrongSecretError();
  }
  return { lock, data: JSON.parse(new TextDecoder().decode(plain)) };
}

// ---- The words that open a file for another delegate ----

// randomWords picks 4 of 1024 words: 40 random bits.
export function randomWords() {
  return Array.from(crypto.getRandomValues(new Uint16Array(4)), (n) => WORDS[n % WORDS.length]).join(" ");
}

// cleanWords forgives capitals, commas and extra spaces in typed words.
export const cleanWords = (text) => (text.toLowerCase().match(/[a-z]+/g) || []).join(" ");
