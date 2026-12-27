// Run with: node --test checklist/
import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { WORDS } from "./words.js";
import { WrongSecretError, cleanWords, listSets, newLock, parsePasscodes, randomWords, seal, unseal } from "./core.js";

const read = (name) => readFileSync(new URL(name, import.meta.url), "utf8");
const sample = read("./testdata/passcodes.txt"); // organizer_test.go checks that the program writes exactly this

test("reads the list that Scramble Organizer copies", () => {
  const data = parsePasscodes(sample);
  assert.equal(data.competition, "Test Open 2026");
  assert.deepEqual(data.rounds.map((r) => [r.date, r.time, r.venue, r.room, r.event, r.round, r.sets.length]), [
    ["2026-03-01", "08:00", "Main Venue", "Main Room", "2x2x2", 1, 1],
    ["2026-03-01", "09:00", "Main Venue", "Main Room", "3x3x3", 1, 2],
    ["2026-03-02", "01:00", "Main Venue", "Main Room", "3x3x3 Fewest Moves", 1, 1],
  ]);
  assert.deepEqual(listSets(data).map((s) => [s.id, s.name, s.code]), [
    [0, "Set A", "p222a"], [1, "Set A", "p333a"], [2, "Set B", "p333b"], [3, "Attempt 1", ""],
  ]);
});

test("reads Windows line ends", () => {
  assert.deepEqual(parsePasscodes(sample.replaceAll("\n", "\r\n")), parsePasscodes(sample));
});

test("refuses text that is not a whole list", () => {
  for (const text of ["", "hello", sample.split("\n").slice(3).join("\n"), "Scramble checklist v1: X", sample + "\nstray line",
    "Scramble checklist v1: X\n3x3x3 Round 1 Set A: abc", "Scramble checklist v1: X\n2026-03-01 08:00 | V | R"]) {
    assert.throws(() => parsePasscodes(text), Error, JSON.stringify(text));
  }
});

test("a sealed list opens only with its secret and shows nothing", async () => {
  const data = parsePasscodes(sample);
  const lock = await newLock("123456");
  const box = await seal(lock, data);
  for (const secret of ["p333a", "3x3x3", "Test Open", "123456"]) assert.ok(!box.includes(secret), secret);
  assert.deepEqual((await unseal(box, "123456")).data, data);
  await assert.rejects(unseal(box, "123457"), WrongSecretError);
  assert.notEqual(JSON.parse(await seal(lock, data)).iv, JSON.parse(box).iv, "every seal needs a new iv");
});

test("a changed file does not open", async () => {
  const box = JSON.parse(await seal(await newLock("a"), { x: 1 }));
  box.data = (box.data[0] === "A" ? "B" : "A") + box.data.slice(1);
  await assert.rejects(unseal(JSON.stringify(box), "a"), WrongSecretError);
});

test("refuses other files, and files that would freeze the phone", async () => {
  const box = JSON.parse(await seal(await newLock("a"), {}));
  for (const text of ["", "hello", "{}", "null", JSON.stringify({ ...box, iterations: 1e12 }), JSON.stringify({ ...box, salt: "*" })]) {
    await assert.rejects(unseal(text, "a"), /not a passcode file/, text);
  }
});

test("the words are 4 of 1024 and typing them is forgiving", () => {
  assert.equal(new Set(WORDS).size, 1024);
  assert.ok(WORDS.every((w) => /^[a-z]{3,7}$/.test(w)));
  const words = randomWords();
  assert.equal(words.split(" ").length, 4);
  assert.equal(cleanWords("  " + words.toUpperCase().replaceAll(" ", ", ") + " "), words);
});

test("the offline copy lists every file that the page uses", () => {
  const sw = read("./sw.js");
  for (const file of ["app.js", "core.js", "words.js", "style.css", "manifest.webmanifest", "icon-180.png", "icon-512.png"]) {
    assert.ok(sw.includes(`"${file}"`), file);
  }
});
