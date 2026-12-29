import test from "node:test";
import assert from "node:assert/strict";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const { computeGridView, computeSquareCellSize, resolveSyncedProfile, hapticPatternFor, computePageDirection, formatDurationMMSS, formatNetRate, formatUptime, emptyCellPositions } = require("./deck.js");
const { DECK_ICON_CATALOG, filterDeckIcons, renderSvgMarkup } = require("./icons.js");

const sampleDeck = {
  activeProfileId: "p1",
  profiles: [
    {
      id: "p1",
      name: "General",
      grid: { cols: 4, rows: 2 },
      pages: [
        {
          id: "pg1",
          name: "Main",
          tiles: [
            { id: "a", col: 0, row: 0, colSpan: 2, rowSpan: 1, label: "Wide" },
            { id: "b", col: 3, row: 1, colSpan: 1, rowSpan: 1, label: "Corner" },
          ],
        },
        { id: "pg2", name: "Apps", tiles: [] },
      ],
      folders: {
        f1: {
          id: "f1",
          name: "System",
          grid: { cols: 3, rows: 2 },
          tiles: [{ id: "back", col: 0, row: 0, colSpan: 1, rowSpan: 1, label: "Back" }],
        },
      },
    },
  ],
};

test("computeGridView resolves pages and nested folders", () => {
  const root = computeGridView(sampleDeck, "p1", 0, []);
  assert.equal(root.cols, 4);
  assert.equal(root.rows, 2);
  assert.equal(root.tiles.length, 2);
  assert.equal(root.folderName, "");

  const inside = computeGridView(sampleDeck, "p1", 0, ["f1"]);
  assert.equal(inside.cols, 3);
  assert.equal(inside.folderName, "System");
  assert.equal(inside.tiles[0].id, "back");
});

test("emptyCellPositions accounts for multi-span tiles", () => {
  const empties = emptyCellPositions(4, 2, sampleDeck.profiles[0].pages[0].tiles);
  // 8 total cells - 2 cells for 'a' - 1 cell for 'b' = 5 empty cells
  assert.equal(empties.length, 5);
  assert.equal(empties.some((p) => p.col === 1 && p.row === 0), false);
});

test("formatDurationMMSS formats countdown cleanly", () => {
  assert.equal(formatDurationMMSS(1500), "25:00");
  assert.equal(formatDurationMMSS(65), "01:05");
  assert.equal(formatDurationMMSS(-5), "00:00");
});

test("computeSquareCellSize keeps 1:1 square keys inside both landscape and portrait phones", () => {
  // Landscape phone 780x280, 5x3 grid -> bounded by height
  const landCell = computeSquareCellSize(780, 280, 5, 3, 10, 28);
  assert.equal(landCell, 77);
  assert.ok(landCell * 5 + 40 + 28 <= 780);
  assert.ok(landCell * 3 + 20 + 28 <= 280);

  // Portrait phone 360x560, 5x3 grid -> bounded by width
  const portCell = computeSquareCellSize(360, 560, 5, 3, 8, 28);
  assert.equal(portCell, 60);
  assert.ok(portCell * 5 + 32 + 28 <= 360);
});

test("formatNetRate and formatUptime format PC metrics cleanly", () => {
  assert.equal(formatNetRate(512), "512 B/s");
  assert.equal(formatNetRate(25 * 1024), "25 KB/s");
  assert.equal(formatNetRate(3.5 * 1024 * 1024), "3.5 MB/s");
  assert.equal(formatUptime(420), "7m");
  assert.equal(formatUptime(3 * 3600 + 15 * 60), "3h 15m");
  assert.equal(formatUptime(2 * 86400 + 4 * 3600), "2d 4h");
});

test("resolveSyncedProfile follows PC activeProfileId updates and respects Multi-Deck pinned device profile", () => {
  const twoProfiles = {
    activeProfileId: "p1",
    profiles: [{ id: "p1", name: "General" }, { id: "p2", name: "Coding" }],
  };
  assert.deepEqual(resolveSyncedProfile("p1", twoProfiles, ""), { profileId: "p1", changed: false });
  assert.deepEqual(resolveSyncedProfile("p1", { ...twoProfiles, activeProfileId: "p2" }, ""), { profileId: "p2", changed: true });
  assert.deepEqual(resolveSyncedProfile("deleted", twoProfiles, ""), { profileId: "p1", changed: true });
  // Multi-Deck pinned device ignores PC activeProfileId changes
  assert.deepEqual(resolveSyncedProfile("p1", { ...twoProfiles, activeProfileId: "p1" }, "p2"), { profileId: "p2", changed: true });
  assert.deepEqual(resolveSyncedProfile("p2", { ...twoProfiles, activeProfileId: "p1" }, "p2"), { profileId: "p2", changed: false });
});

test("hapticPatternFor returns perceptible mobile pulse durations", () => {
  assert.equal(hapticPatternFor("tap"), 30);
  assert.equal(hapticPatternFor("light"), 22);
  assert.deepEqual(hapticPatternFor("double"), [35, 45, 35]);
  assert.deepEqual(hapticPatternFor("error"), [45, 35, 45]);
});

test("computePageDirection returns directional slide sign", () => {
  assert.equal(computePageDirection(0, 1), 1);
  assert.equal(computePageDirection(2, 0), -1);
  assert.equal(computePageDirection(1, 1), 0);
});

test("built-in Stream Deck icon library supports brand logos, categories, and search", () => {
  assert.ok(DECK_ICON_CATALOG.length >= 140);
  const obsMatches = filterDeckIcons("stream", "obs");
  assert.ok(obsMatches.some((x) => x.id === "si-obs"));
  assert.ok(renderSvgMarkup("si-obs", "tile-svg").includes('fill="currentColor"'));
  assert.ok(renderSvgMarkup("mic", "tile-svg").includes('stroke="currentColor"'));
  const smartLight = filterDeckIcons("smart", "den");
  assert.ok(smartLight.some((x) => x.id === "lightbulb"));
});
