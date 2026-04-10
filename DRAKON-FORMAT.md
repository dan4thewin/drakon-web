# .drakon File Format Specification

Reverse-engineered from DrakonHub Desktop v1.0.0 (`drakon_canvas.js`),
validated by `internal/drakon` (Go library) and `test_drakon_format.js`
(43+ tests against the editor's actual parsing and layout engine).

## Overview

A `.drakon` file is a single JSON object representing a DRAKON flowchart.
The editor parses it in `buildDiagramModel()`, lays it out in
`buildVisuals()`, and exports it via `exportJson()`.

## Top-Level Structure

```json
{
  "items": { ... },
  "type": "drakon",
  "name": "Diagram Name",
  "params": "",
  "description": "",
  "style": "{\"maxWidth\":150,\"background\":\"#c0d0ff\"}",
  "id": "filename.drakon"
}
```

| Field         | Type   | Required | Notes |
|---------------|--------|----------|-------|
| `items`       | object | Yes      | Map of node ID → node object. Empty `{}` is valid (editor creates a default branch + end). |
| `type`        | string | No       | Defaults to `"drakon"`. Also accepts `"graf"` (mind map) and `"free"` (freeform). |
| `name`        | string | No       | Diagram title. Shown in the editor header bar. Set when creating a diagram via "New" in DrakonHub. If absent, the editor falls back to displaying `id` (the filename). |
| `id`          | string | No       | Filename. Set by the editor on save (e.g., `"ConserveD.drakon"`). Used for IndexedDB keys, recent files, and title bar fallback when `name` is absent. |
| `params`      | string | No       | Parameters text, displayed below the title. |
| `description` | string | No       | Description text. |
| `style`       | string | No       | JSON-encoded string with diagram-level styling. See **Diagram Style** below. |


## Node IDs

Item keys are string IDs. They can be:
- Numeric strings (`"1"`, `"2"`, `"22"`) — the editor generates sequential integers
- Arbitrary strings (`"a"`, `"start"`) — accepted but unusual
- Non-sequential — gaps in numbering are fine

The editor assigns the next available integer ID when creating new nodes.

## Node Types

### Core flow nodes

| Type        | Purpose                        | Required fields                     |
|-------------|--------------------------------|-------------------------------------|
| `branch`    | Silhouette skewer header       | `content`, `one`, `branchId`        |
| `action`    | Process step (rectangle)       | `one`                               |
| `question`  | Decision diamond               | `content`, `one`, `two`             |
| `end`       | Terminator (rounded rectangle) | (none)                              |
| `loopbegin` | Loop start (arrow icon)        | `content`, `one`                    |
| `loopend`   | Loop end (arrow icon)          | `one`                               |

### Annotation nodes

| Type        | Purpose                        | Required fields                     |
|-------------|--------------------------------|-------------------------------------|
| `callout`   | Speech bubble annotation       | `content`, positioning fields       |
| `comment`   | Comment (not connected)        | `content`                           |

### Advanced nodes (less common)

| Type        | Purpose                        | Required fields                     |
|-------------|--------------------------------|-------------------------------------|
| `select`    | Multi-way switch               | `content`, `one`                    |
| `case`      | Case branch of a select        | `content`, `one`                    |
| `address`   | Cross-reference to a branch    | `content`                           |
| `insertion` | Subroutine call                | `content`, `one`                    |
| `parbegin`  | Parallel begin                 | `one`                               |
| `parend`    | Parallel end                   | `one`                               |

## Node Fields

### Common fields

| Field       | Type   | Notes |
|-------------|--------|-------|
| `type`      | string | **Required.** One of the types above. |
| `content`   | string | Display text. HTML allowed (`<p>`, `<b>`, `<br>`). Bare text also works — `<p>` wrapping is optional. |
| `one`       | string | Next node ID (the "yes"/continue path). |
| `two`       | string | Alternate path (the "no" path). **Required on `question` nodes.** Tolerated on other types (DrakonHub adds empty `two` fields during editing). |
| `style`     | string | JSON-encoded per-node styling. See **Node Style** below. |

### Branch-specific fields

| Field       | Type       | Notes |
|-------------|------------|-------|
| `branchId`  | int or string | Determines branch ordering in a silhouette. Branches are sorted by `branchId` (numeric subtraction — strings are coerced). The lowest `branchId` is the entry point. |

### Question-specific fields

| Field   | Type | Notes |
|---------|------|-------|
| `flag1` | int  | `1` = "no" exit goes right. `0` or absent = "no" exit goes left. |

### Callout-specific fields

| Field    | Type | Notes |
|----------|------|-------|
| `left`   | int  | X position of the callout box. |
| `top`    | int  | Y position of the callout box. |
| `width`  | int  | Width of the callout box. |
| `height` | int  | Height of the callout box. |
| `px`     | int  | X offset of the speech bubble pointer. |
| `py`     | int  | Y offset of the speech bubble pointer. |
| `zIndex` | int  | Layer ordering. |

### Other optional fields (set by editor)

| Field       | Type   | Notes |
|-------------|--------|-------|
| `w`         | int    | Width hint. |
| `side`      | string | Side attachment. |
| `link`      | string | Hyperlink. |
| `margin`    | int    | Margin override. |
| `secondary` | string | Secondary content. |
| `parent`    | string | Parent node ID (mind maps). |
| `ordinal`   | int    | Sort order (mind maps). |
| `treeType`  | string | Tree layout type (mind maps). |
| `collapsed` | bool   | Collapsed state (mind maps). |
| `image`     | string | Image reference. |

## Diagram Structure

### Primitive (single-branch)

The simplest valid diagram: one `branch` → actions/questions → `end`.

```json
{
  "items": {
    "1": { "type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>" },
    "2": { "type": "action", "content": "<p>Do something</p>", "one": "3" },
    "3": { "type": "end" }
  },
  "type": "drakon"
}
```

### Silhouette (multi-branch)

Multiple branches connected by a horizontal rail. Branches are ordered by
`branchId`. The last node of each branch's chain should point to the next
branch node via `one`, and the final branch contains the `end` node.

```json
{
  "items": {
    "1": { "type": "branch", "branchId": 1, "one": "2", "content": "<p>Input</p>" },
    "2": { "type": "action", "content": "<p>Read file</p>", "one": "3" },
    "3": { "type": "branch", "branchId": 2, "one": "4", "content": "<p>Process</p>" },
    "4": { "type": "action", "content": "<p>Transform</p>", "one": "5" },
    "5": { "type": "branch", "branchId": 3, "one": "6", "content": "<p>Done</p>" },
    "6": { "type": "end" }
  },
  "type": "drakon"
}
```

### Cross-branch jumps

A `question` node's `two` (or `one`) can point to a branch node in a
different skewer. This creates a connecting arrow across the silhouette.
Cyclic jumps (pointing back to an earlier branch) are valid — the editor
renders them as backward arrows along the rail.

```json
"4": { "type": "question", "content": "<p>Retry?</p>", "one": "5", "two": "1", "flag1": 1 }
```
Here `two` points to branch node `"1"`, creating a loop back to the first branch.

### Loops

`loopbegin` and `loopend` must be paired. The `one` chain from `loopbegin`
must reach a `loopend` before reaching `end` or a branch.

```json
{
  "items": {
    "1": { "type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>" },
    "2": { "type": "loopbegin", "content": "<p>For each item</p>", "one": "3" },
    "3": { "type": "action", "content": "<p>Process item</p>", "one": "4" },
    "4": { "type": "loopend", "one": "5" },
    "5": { "type": "end" }
  },
  "type": "drakon"
}
```

## Styling

### Diagram style

Top-level `"style"` is a JSON-encoded string:

```json
"style": "{\"maxWidth\":150,\"background\":\"#c0d0ff\"}"
```

| Field        | Type   | Notes |
|--------------|--------|-------|
| `maxWidth`   | int    | Maximum node width in pixels. |
| `background` | string | Background color (CSS color string). |

### Node style

Per-node `"style"` is a JSON-encoded string:

```json
"style": "{\"font\":\"15px Arimo\",\"iconBack\":\"#ffffd3\"}"
```

| Field          | Type   | Notes |
|----------------|--------|-------|
| `font`         | string | CSS font declaration (e.g., `"15px Arimo"`). |
| `iconBack`     | string | Background color of the node icon. |
| `color`        | string | Text color. |
| `iconBorder`   | string | Border color. |
| `internalLine` | string | Internal line color. |
| `lineHeight`   | string | Line height. |
| `textAlign`    | string | Text alignment. |
| `borderStyle`  | string | CSS border style. |
| `borderWidth`  | string | Border width. |
| `shadowOffsetX`| int    | Shadow X offset. |
| `shadowOffsetY`| int    | Shadow Y offset. |
| `shadowColor`  | string | Shadow color. |
| `shadowBlur`   | int    | Shadow blur radius. |

## Validation Rules Summary

**Hard errors (editor will fail to render):**
- Questions must have `content`
- Questions must have `two`
- `loopbegin` must have `content`
- `loopbegin` must have a matching `loopend` reachable via `one` chain
- `select` must have `content`
- All `one`/`two` targets must reference existing node IDs

**Tolerated (editor accepts without error):**
- Missing `name` (defaults to empty string)
- Missing `type` (defaults to `"drakon"`)
- `branchId` as string (coerced by numeric subtraction)
- Missing `branchId` on branch (sorts unpredictably — avoid)
- `branchId` on non-branch nodes (ignored)
- `end` node with `content`, `one`, or other extra fields
- Multiple `end` nodes
- `two` field on non-question nodes (DrakonHub adds these)
- `flag1` absent on questions (defaults to 0)
- Content without `<p>` tags (bare text works)
- Cyclic graphs (branch jumping back to earlier branch)
- Callout nodes with no connection to the flow graph

## Agent Guidelines

When generating `.drakon` files:

1. **Start from `template.drakon`** if one exists — it has the house styling.
2. **Use sequential integer string IDs** (`"1"`, `"2"`, ...).
3. **Always set `branchId` as an integer** on branch nodes, starting from 1.
4. **Wrap content in `<p>` tags** for consistency, even though bare text works.
5. **Always set `two` on question nodes.** The editor crashes without it.
6. **Set `flag1: 1` on questions** for right-exit "no" path (standard DRAKON convention for silhouettes).
7. **End the last branch with an `end` node.** Only one `end` needed.
8. **Chain branches:** each branch's last node should point (`one`) to the next branch node.
9. **For cross-branch jumps:** point `one` or `two` directly to the target branch node's ID.
10. **For styling:** copy the `style` string from an existing chart. The `iconBack` field colors the node background (e.g., `#ffffd3` for yellow questions).
11. **For callouts:** position with `left`, `top`, `width`, `height`; the `px`/`py` offsets point the speech bubble arrow.
12. **Validate with:** `./drakon-web -validate file.drakon`
