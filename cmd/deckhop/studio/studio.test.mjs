import test from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { canPlaceTile, moveOrSwapTile, formatRecordedHotkey, renameProfileInDeck, findFirstEmptySlot } = require("./studio.js");

test("canPlaceTile checks grid bounds and tile overlaps", () => {
  const tiles = [
    { id: "a", col: 0, row: 0, colSpan: 2, rowSpan: 1 },
    { id: "b", col: 2, row: 0, colSpan: 1, rowSpan: 1 },
  ];
  assert.equal(canPlaceTile(tiles, 5, 3, 1, 0, 1, 1, ""), false);
  assert.equal(canPlaceTile(tiles, 5, 3, 3, 0, 2, 1, ""), true);
  assert.equal(canPlaceTile(tiles, 5, 3, 4, 0, 2, 1, ""), false);
  assert.equal(canPlaceTile(tiles, 5, 3, 0, 0, 2, 2, "a"), true);
});

test("moveOrSwapTile moves into empty space and swaps occupied cells", () => {
  const tiles = [
    { id: "a", col: 0, row: 0, colSpan: 1, rowSpan: 1 },
    { id: "b", col: 1, row: 0, colSpan: 1, rowSpan: 1 },
  ];
  const moved = moveOrSwapTile(tiles, 5, 3, "a", 4, 2);
  assert.equal(moved.ok, true);
  assert.equal(moved.tiles.find((t) => t.id === "a").col, 4);
  assert.equal(moved.tiles.find((t) => t.id === "a").row, 2);

  const swapped = moveOrSwapTile(tiles, 5, 3, "a", 1, 0);
  assert.equal(swapped.ok, true);
  assert.equal(swapped.tiles.find((t) => t.id === "a").col, 1);
  assert.equal(swapped.tiles.find((t) => t.id === "b").col, 0);
});

test("formatRecordedHotkey normalizes modifiers and F-keys", () => {
  assert.equal(formatRecordedHotkey({ ctrlKey: true, shiftKey: true, altKey: false, metaKey: false, key: "p" }), "Ctrl+Shift+P");
  assert.equal(formatRecordedHotkey({ ctrlKey: false, shiftKey: false, altKey: false, metaKey: false, key: "f13" }), "F13");
  assert.equal(formatRecordedHotkey({ ctrlKey: true, shiftKey: false, altKey: false, metaKey: false, key: "Control" }), "");
});

test("renameProfileInDeck trims and updates target profile name safely", () => {
  const deck = { profiles: [{ id: "p1", name: "Old" }, { id: "p2", name: "Other" }] };
  assert.deepEqual(renameProfileInDeck(deck, "p1", "  Stream Pro  "), { ok: true, name: "Stream Pro" });
  assert.equal(deck.profiles[0].name, "Stream Pro");
  assert.equal(renameProfileInDeck(deck, "p1", "   ").ok, false);
  assert.equal(renameProfileInDeck(deck, "missing", "Test").ok, false);
});

test("findFirstEmptySlot finds available 1x1 and 2x1 spaces for beginner templates", () => {
  const tiles = [
    { id: "a", col: 0, row: 0, colSpan: 1, rowSpan: 1 },
    { id: "b", col: 2, row: 0, colSpan: 1, rowSpan: 1 },
  ];
  assert.deepEqual(findFirstEmptySlot(tiles, 4, 2, 1, 1), { col: 1, row: 0 });
  assert.deepEqual(findFirstEmptySlot(tiles, 4, 2, 2, 1), { col: 0, row: 1 });
});
