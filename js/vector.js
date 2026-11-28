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

const shapes = [];  // from the bottom to the top: {id, kind, x0, y0, x1, y1}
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

const coords = (s) => `${s.x0} ${s.y0} ${s.x1} ${s.y1}`;

// Shows the frame of the selected shape and writes the status line.
function show() {
    let script = "", what = "no selection";
    if (sel) {
        const l = Math.min(sel.x0, sel.x1), r = Math.max(sel.x0, sel.x1);
        const t = Math.min(sel.y0, sel.y1), b = Math.max(sel.y0, sel.y1);
        script += `.c coords sel ${l - 3} ${t - 3} ${r + 3} ${b + 3}\n.c itemconfigure sel -state normal\n.c raise sel\n`;
        what = `selected s${sel.id} ${sel.kind}`;
    } else {
        script += ".c itemconfigure sel -state hidden\n";
    }
    script += `.status configure -text {tool ${tool} | ${shapes.length} shapes | ${what}}`;
    tk.eval(script);
}

function press(x, y) {
    tk.eval("focus .c");
    if (tool === "select") {
        sel = shapes.findLast((s) => hit(s, x, y)) ?? null;
        drag = sel ? [x, y] : null;
    } else {
        sel = { id: next++, kind: tool, x0: x, y0: y, x1: x, y1: y };
        const item = { rect: "rectangle", oval: "oval", line: "line" }[tool];
        const style = tool === "line" ? "-width 3" : "-outline #1e3a8a -width 2";
        tk.eval(`.c create ${item} ${coords(sel)} -fill ${COLORS[color]} ${style} -tags {shape s${sel.id}}`);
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
    tk.eval(`.c coords s${sel.id} ${coords(sel)}`);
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
            tk.eval(`.c coords s${sel.id} ${coords(sel)}`);
        }
    }
    drag = null;
    show();
}

// Removes the selected shape.
function remove() {
    if (sel) {
        shapes.splice(shapes.indexOf(sel), 1);
        tk.eval(`.c delete s${sel.id}`);
    }
    sel = null;
    show();
}

// Sets the color of the next shape and of the selected shape.
function fill(i) {
    color = i;
    if (sel) tk.eval(`.c itemconfigure s${sel.id} -fill ${COLORS[i]}`);
    tk.eval(`.tools.now configure -background ${COLORS[i]}`);
}

let s = "wm title . Vector\nframe .tools\n";
for (const t of TOOLS) {
    const cmd = tk.on(() => { tool = t; show(); });
    s += `button .tools.${t} -text ${t} -command {${cmd}}\npack .tools.${t} -side left -padx 2\n`;
}
const del = tk.on(remove);
s += `button .tools.delete -text delete -command {${del}}\npack .tools.delete -side left -padx 8\n`;
COLORS.forEach((c, i) => {
    const cmd = tk.on(() => fill(i));
    s += `frame .tools.c${i} -width 22 -height 22 -background ${c}\nbind .tools.c${i} <Button-1> {${cmd}}\npack .tools.c${i} -side left -padx 2\n`;
});
s += `frame .tools.now -width 44 -height 22 -background ${COLORS[0]}
pack .tools.now -side right -padx 2
canvas .c -width 600 -height 380 -background white -highlightthickness 0 -borderwidth 0
label .status -anchor w
pack .tools -fill x -padx 6 -pady 6
pack .c -padx 6
pack .status -fill x -padx 6 -pady 4
.c create rectangle 0 0 0 0 -outline #2563eb -dash {4 3} -state hidden -tags sel
bind .c <ButtonPress-1> {${tk.on((x, y) => press(Number(x), Number(y)))} %x %y}
bind .c <B1-Motion> {${tk.on((x, y) => motion(Number(x), Number(y)))} %x %y}
bind .c <ButtonRelease-1> {${tk.on(release)}}
bind .c <Delete> {${del}}
bind .c <BackSpace> {${del}}
`;
tk.eval(s);
show();
