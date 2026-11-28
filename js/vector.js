// The vector drawing app: a canvas with rectangles, ellipses, and lines.
// A drag with a shape tool draws a shape. The select tool selects the
// top shape under the pointer, and a drag moves it. Delete removes the
// selected shape, and a color button changes its fill.
//
// The app has the list of the shapes and does the hit test: the box of a
// rectangle, the equation of an ellipse, and the distance to a line. The
// canvas only draws the items.
const COLORS = ["#60a5fa", "#f87171", "#34d399", "#fbbf24", "#a78bfa"];
const TOOLS = ["select", "rect", "oval", "line"];

const shapes = [];  // from the bottom to the top: {id, kind, item, x0, y0, x1, y1}
let sel = null;     // the selected shape
let next = 1;
let tool = "rect";
let color = 0;
let drag = null;    // null, "draw", or the last point of a move: [x, y]

// True when the point is on the shape.
function hit(s, x, y) {
    if (s.kind === "rect") return x >= s.x0 && x <= s.x1 && y >= s.y0 && y <= s.y1;
    if (s.kind === "oval") {
        const rx = (s.x1 - s.x0) / 2, ry = (s.y1 - s.y0) / 2;
        if (rx <= 0 || ry <= 0) return false;
        const dx = (x - s.x0 - rx) / rx, dy = (y - s.y0 - ry) / ry;
        return dx * dx + dy * dy <= 1;
    }
    // The distance from the point to the segment, at most 5.
    const vx = s.x1 - s.x0, vy = s.y1 - s.y0;
    const len2 = vx * vx + vy * vy;
    const t = len2 === 0 ? 0 : Math.min(Math.max(((x - s.x0) * vx + (y - s.y0) * vy) / len2, 0), 1);
    const dx = x - s.x0 - t * vx, dy = y - s.y0 - t * vy;
    return dx * dx + dy * dy <= 25;
}

// Moves the item to the corners of the shape.
const place = (s) => s.item.setCoords(s.x0, s.y0, s.x1, s.y1);

// Shows the frame of the selected shape and writes the status line.
function show() {
    let what = "no selection";
    if (sel) {
        const l = Math.min(sel.x0, sel.x1), r = Math.max(sel.x0, sel.x1);
        const t = Math.min(sel.y0, sel.y1), b = Math.max(sel.y0, sel.y1);
        frame.setCoords(l - 3, t - 3, r + 3, b + 3).configure({ state: "normal" }).raise();
        what = `selected s${sel.id} ${sel.kind}`;
    } else {
        frame.configure({ state: "hidden" });
    }
    status.configure({ text: `tool ${tool} | ${shapes.length} shapes | ${what}` });
}

function press(x, y) {
    canvas.focus();
    if (tool === "select") {
        sel = shapes.findLast((s) => hit(s, x, y)) ?? null;
        drag = sel ? [x, y] : null;
    } else {
        const fill = COLORS[color];
        const item = tool === "rect" ? canvas.createRect(x, y, x, y, { fill, outline: "#1e3a8a", width: 2 })
            : tool === "oval" ? canvas.createOval(x, y, x, y, { fill, outline: "#1e3a8a", width: 2 })
            : canvas.createLine([x, y, x, y], { fill, width: 3 });
        item.configure({ id: `s${next}` });
        sel = { id: next++, kind: tool, item, x0: x, y0: y, x1: x, y1: y };
        shapes.push(sel);
        drag = "draw";
    }
    show();
}

function motion(x, y) {
    if (!sel || !drag) return;
    if (drag === "draw") {
        sel.x1 = x;
        sel.y1 = y;
    } else {
        const dx = x - drag[0], dy = y - drag[1];
        sel.x0 += dx; sel.x1 += dx;
        sel.y0 += dy; sel.y1 += dy;
        drag = [x, y];
    }
    place(sel);
    show();
}

function release() {
    if (drag === "draw" && sel) {
        if (Math.abs(sel.x1 - sel.x0) < 3 && Math.abs(sel.y1 - sel.y0) < 3) {
            // A click with a shape tool draws no shape.
            remove();
        } else if (sel.kind !== "line") {
            // A rectangle and an ellipse keep the top left corner first.
            [sel.x0, sel.x1] = [Math.min(sel.x0, sel.x1), Math.max(sel.x0, sel.x1)];
            [sel.y0, sel.y1] = [Math.min(sel.y0, sel.y1), Math.max(sel.y0, sel.y1)];
            place(sel);
        }
    }
    drag = null;
    show();
}

// Removes the selected shape.
function remove() {
    if (sel) {
        shapes.splice(shapes.indexOf(sel), 1);
        sel.item.delete();
    }
    sel = null;
    show();
}

// Sets the color of the next shape and of the selected shape.
function fill(i) {
    color = i;
    if (sel) sel.item.configure({ fill: COLORS[i] });
    now.configure({ background: COLORS[i] });
}

const root = tk.root.setTitle("Vector");
const bar = new tk.Frame(root);
const canvas = new tk.Canvas(root, { id: "canvas", width: 600, height: 380, background: "#ffffff", highlightthickness: 0, borderwidth: 0 });
const status = new tk.Label(root, { id: "status", anchor: "w" });
// Shows the color of the next shape.
const now = new tk.Frame(bar, { width: 44, height: 22, background: COLORS[0] });
// The frame of the selected shape.
const frame = canvas.createRect(0, 0, 0, 0, { id: "sel", outline: "#2563eb", dash: 4, state: "hidden" });

for (const t of TOOLS) {
    new tk.Button(bar, { id: t, text: t, command: () => { tool = t; show(); } }).pack({ side: "left", padx: 2 });
}
new tk.Button(bar, { id: "delete", text: "delete", command: remove }).pack({ side: "left", padx: 8 });
COLORS.forEach((c, i) => {
    new tk.Frame(bar, { id: `c${i}`, width: 22, height: 22, background: c })
        .pack({ side: "left", padx: 2 })
        .bind("button_press", () => fill(i));
});
now.pack({ side: "right", padx: 2 });
bar.pack({ fill: "x", padx: 6, pady: 6 });
canvas.pack({ padx: 6 });
status.pack({ fill: "x", padx: 6, pady: 4 });

canvas.bind("button_press", (e) => press(e.x, e.y));
canvas.bind("button_motion", (e) => motion(e.x, e.y));
canvas.bind("button_release", release);
canvas.bindKey("Delete", remove);
canvas.bindKey("BackSpace", remove);
show();
