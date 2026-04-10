/**
 * .drakon format test harness
 *
 * Validates .drakon JSON by reimplementing the parsing logic from
 * drakon_canvas.js buildDiagramModel() + buildVisuals().
 *
 * This tests what the editor actually accepts, not the pseudocode exporter.
 * drakongen.js has been removed from the codebase.
 *
 * Usage: node test_drakon_format.js
 */

const fs = require("fs");
const path = require("path");

// --- Reimplement buildDiagramModel parsing logic ---

function validateDrakon(jsonStr) {
  let parsed;
  try {
    parsed = JSON.parse(jsonStr);
  } catch (e) {
    return { valid: false, error: "JSON parse: " + e.message };
  }

  if (typeof parsed !== "object" || parsed === null) {
    return { valid: false, error: "Top level must be an object" };
  }

  const type = parsed.type || "drakon";
  // buildDiagramModel: type defaults to "drakon"
  // buildVisuals: throws on unexpected type (only "drakon", "graf", "free")
  if (!["drakon", "graf", "free"].includes(type)) {
    return { valid: false, error: `Unknown type: ${type}` };
  }

  const items = parsed.items || {};

  if (typeof items !== "object") {
    return { valid: false, error: "'items' must be an object" };
  }

  // Empty items is valid — buildDiagramModel creates a default branch+end
  if (Object.keys(items).length === 0) {
    return { valid: true, info: "empty diagram, defaults created" };
  }

  const errors = [];
  const warnings = [];
  const ids = new Set(Object.keys(items));
  const branches = [];  // {id, branchId}
  let endCount = 0;

  for (const [id, item] of Object.entries(items)) {
    if (typeof item !== "object" || item === null) {
      errors.push(`Node ${id}: not an object`);
      continue;
    }

    const t = item.type;
    if (!t) {
      errors.push(`Node ${id}: missing type`);
      continue;
    }

    // --- Branches ---
    if (t === "branch") {
      branches.push({ id, branchId: item.branchId });
    }

    // --- End ---
    if (t === "end") {
      endCount++;
    }

    // --- Questions require content (findStartNode throws) ---
    if (t === "question" && !item.content) {
      errors.push(`Node ${id}: question must have content`);
    }

    // --- Questions require 'two' (connectBack crashes) ---
    if (t === "question" && !item.two) {
      errors.push(`Node ${id}: question must have 'two' field`);
    }

    // --- Loopbegin requires content (findStartNode throws) ---
    if (t === "loopbegin" && !item.content) {
      errors.push(`Node ${id}: loopbegin must have content`);
    }

    // --- Select requires content (findStartNode throws) ---
    if (t === "select" && !item.content) {
      errors.push(`Node ${id}: select must have content`);
    }

    // --- Validate targets exist ---
    if (item.one && typeof item.one === "string" && item.one !== "") {
      if (!ids.has(item.one)) {
        errors.push(`Node ${id}: 'one' target '${item.one}' does not exist`);
      }
    }
    if (item.two && typeof item.two === "string" && item.two !== "") {
      if (!ids.has(item.two)) {
        errors.push(`Node ${id}: 'two' target '${item.two}' does not exist`);
      }
    }

    // --- Informational warnings ---
    if (t !== "question" && item.two && item.two !== "") {
      warnings.push(`Node ${id} (${t}): has non-empty 'two' (usually only on questions)`);
    }
  }

  // --- Loopbegin/loopend pairing (markLoopBody throws if no loopend) ---
  for (const [id, item] of Object.entries(items)) {
    if (item.type === "loopbegin") {
      let found = false;
      let nextId = item.one;
      const visited = new Set();
      while (nextId && !visited.has(nextId)) {
        visited.add(nextId);
        const next = items[nextId];
        if (!next) break;
        if (next.type === "loopend") { found = true; break; }
        if (next.type === "loopbegin") {
          // nested loop — skip its body
          let inner = next.one;
          const innerVisited = new Set();
          while (inner && !innerVisited.has(inner)) {
            innerVisited.add(inner);
            const innerNode = items[inner];
            if (!innerNode) break;
            if (innerNode.type === "loopend") { inner = innerNode.one; break; }
            inner = innerNode.one;
          }
          nextId = inner;
          continue;
        }
        nextId = next.one;
      }
      if (!found) {
        errors.push(`Node ${id}: loopbegin without matching loopend`);
      }
    }
  }

  // --- Branch ordering (compareBranches sorts by branchId) ---
  if (branches.length > 0) {
    branches.sort((a, b) => (a.branchId || 0) - (b.branchId || 0));
  }

  if (errors.length > 0) {
    return { valid: false, errors, warnings };
  }

  return { valid: true, warnings, branches: branches.length, ends: endCount };
}

// --- Test infrastructure ---
let passed = 0;
let failed = 0;
let total = 0;

function test(label, json, expectPass) {
  total++;
  const result = validateDrakon(json);
  const pass = result.valid;
  if (pass === expectPass) {
    passed++;
    console.log(`  PASS: ${label}`);
  } else {
    failed++;
    if (expectPass) {
      const msg = result.error || (result.errors || []).join("; ");
      console.log(`  FAIL: ${label} → ${msg}`);
    } else {
      console.log(`  XPASS: ${label} (expected fail but passed)`);
    }
  }
}

// ============================================================
// Tests — informed by drakon_canvas.js source analysis
// ============================================================

console.log("\n=== Minimal valid charts ===\n");

test("empty items (defaults created)", JSON.stringify({
  items: {}, type: "drakon", name: "empty"
}), true);

test("minimal: one branch + end", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon", name: "minimal"
}), true);

test("one action", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", content: "<p>Do thing</p>", one: "3" },
    "3": { type: "end" }
  }, type: "drakon", name: "one action"
}), true);

console.log("\n=== Top-level fields ===\n");

test("missing name (optional)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("missing type (defaults to drakon)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, name: "no type"
}), true);

test("wrong type field (buildVisuals throws)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "notdrakon", name: "wrong type"
}), false);

test("style as JSON string", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon", name: "styled", style: '{"background":"#c0d0ff","maxWidth":150}'
}), true);

console.log("\n=== Content formats ===\n");

test("content with <p> tags", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", content: "<p>Do thing</p>", one: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("bare text (no <p> tags)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "Start" },
    "2": { type: "action", content: "Do thing", one: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("empty content on action", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", content: "", one: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("no content field on action", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", one: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

console.log("\n=== branchId ===\n");

test("branchId as integer", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("branchId as string (coerced by subtraction)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: "1", one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("branchId starting at 0", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 0, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("missing branchId (treated as undefined → NaN → sorts to end)", JSON.stringify({
  items: {
    "1": { type: "branch", one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("branchId on non-branch (ignored)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", branchId: 99, content: "<p>Do</p>", one: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

console.log("\n=== end node ===\n");

test("end with no extra fields", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), true);

test("end with content (tolerated)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end", content: "<p>Done</p>" }
  }, type: "drakon"
}), true);

test("end with one (tolerated)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end", one: "1" }
  }, type: "drakon"
}), true);

test("multiple end nodes (tolerated)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

console.log("\n=== Questions ===\n");

test("question with flag1=1", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "question", content: "<p>Yes?</p>", one: "3", two: "3", flag1: 1 },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("question with flag1=0", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "question", content: "<p>Yes?</p>", one: "3", two: "3", flag1: 0 },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("question without flag1 (defaults to 0)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "question", content: "<p>Yes?</p>", one: "3", two: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("question without content (findStartNode throws)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "question", one: "3", two: "3" },
    "3": { type: "end" }
  }, type: "drakon"
}), false);

test("question without two (connectBack crashes)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "question", content: "<p>Yes?</p>", one: "3", flag1: 1 },
    "3": { type: "end" }
  }, type: "drakon"
}), false);

test("question two to branch (cross-branch jump)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>First</p>" },
    "2": { type: "question", content: "<p>OK?</p>", one: "3", two: "1", flag1: 1 },
    "3": { type: "branch", branchId: 2, one: "4", content: "<p>End</p>" },
    "4": { type: "end" }
  }, type: "drakon"
}), true);

console.log("\n=== Silhouette (multi-branch) ===\n");

test("two branches + end", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>First</p>" },
    "2": { type: "action", content: "<p>Do A</p>", one: "3" },
    "3": { type: "branch", branchId: 2, one: "4", content: "<p>End</p>" },
    "4": { type: "end" }
  }, type: "drakon"
}), true);

test("five branches with cyclic jump", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Startup</p>" },
    "2": { type: "action", content: "<p>Init</p>", one: "3" },
    "3": { type: "branch", branchId: 2, one: "4", content: "<p>Loop</p>" },
    "4": { type: "action", content: "<p>Work</p>", one: "5" },
    "5": { type: "branch", branchId: 3, one: "6", content: "<p>Check</p>" },
    "6": { type: "question", content: "<p>Continue?</p>", one: "7", two: "3", flag1: 1 },
    "7": { type: "branch", branchId: 4, one: "8", content: "<p>Done</p>" },
    "8": { type: "branch", branchId: 5, one: "9", content: "<p>Exit</p>" },
    "9": { type: "end" }
  }, type: "drakon"
}), true);

console.log("\n=== Loops ===\n");

test("simple loop", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "loopbegin", content: "<p>For each</p>", one: "3" },
    "3": { type: "action", content: "<p>Process</p>", one: "4" },
    "4": { type: "loopend", one: "5" },
    "5": { type: "end" }
  }, type: "drakon"
}), true);

test("loopbegin without content (throws)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "loopbegin", one: "3" },
    "3": { type: "loopend", one: "4" },
    "4": { type: "end" }
  }, type: "drakon"
}), false);

test("loopbegin without loopend (throws)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "loopbegin", content: "<p>Loop</p>", one: "3" },
    "3": { type: "action", content: "<p>Do</p>", one: "4" },
    "4": { type: "end" }
  }, type: "drakon"
}), false);

console.log("\n=== Callouts ===\n");

test("callout (free-floating annotation)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "end" },
    "10": { type: "callout", left: 100, top: 50, width: 200, height: 30,
            px: -30, py: 20, zIndex: 0, content: "<p>Note</p>" }
  }, type: "drakon"
}), true);

console.log("\n=== Edge cases ===\n");

test("non-sequential string IDs", JSON.stringify({
  items: {
    "a": { type: "branch", branchId: 1, one: "b", content: "<p>Start</p>" },
    "b": { type: "action", content: "<p>Do</p>", one: "c" },
    "c": { type: "end" }
  }, type: "drakon"
}), true);

test("two on action (DrakonHub artifact, harmless)", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", content: "<p>Do</p>", one: "3", two: "" },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("node style as JSON string", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "2", content: "<p>Start</p>" },
    "2": { type: "action", content: "<p>Do</p>", one: "3",
           style: '{"font":"15px Arimo","iconBack":"#ffffd3"}' },
    "3": { type: "end" }
  }, type: "drakon"
}), true);

test("target to nonexistent node", JSON.stringify({
  items: {
    "1": { type: "branch", branchId: 1, one: "99", content: "<p>Start</p>" },
    "2": { type: "end" }
  }, type: "drakon"
}), false);

test("empty JSON object", "{}", true);

test("invalid JSON", "not json at all", false);

// --- Real .drakon files ---
console.log("\n=== Real .drakon files ===\n");

const chartsDir = path.join(__dirname, "charts");
const testFiles = [
  path.join(chartsDir, "safebash.drakon"),
  path.join(chartsDir, "ConserveD.drakon"),
  path.join(chartsDir, "template.drakon"),
  path.join(chartsDir, "trivial.drakon"),
  path.join(chartsDir, "Example oomd.drakon"),
];

for (const f of testFiles) {
  if (fs.existsSync(f)) {
    const json = fs.readFileSync(f, "utf8");
    test(path.basename(f), json, true);
  } else {
    console.log(`  SKIP: ${f} not found`);
  }
}

// --- Summary ---
console.log(`\n=== Results: ${passed}/${total} passed, ${failed} failed ===\n`);
process.exit(failed > 0 ? 1 : 0);
