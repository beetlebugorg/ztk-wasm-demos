// The spreadsheet app: a grid of 8 columns and 12 rows on a canvas, and
// a formula bar. A formula starts with "=". It has numbers, cell names,
// + - * /, parentheses, and SUM(A1:B3).
//
// The parser is a recursive descent parser that computes the value as it
// reads. A cell name computes the value of that cell first. A mark for
// each cell finds a cycle: a cell that is in progress gives #CYCLE. Each
// edit computes each cell again, and the app sends a command only for a
// cell whose text changed.
//
// A value is undefined for an empty cell, a number, a text, or an
// Error with the text of the error such as #REF.
const COLS = 8, ROWS = 12;
const CW = 84, RH = 24; // the width of a column and the height of a row
const HW = 40, HH = 24; // the width of the header column and the height of the header row
const N = COLS * ROWS;

const raw = new Array(N).fill("");   // the text that the user typed, for each cell
const val = new Array(N);            // the value of each cell
const mark = new Uint8Array(N);      // 0: not computed, 1: in progress, 2: done
const shown = new Array(N).fill(""); // the text that the canvas shows
let cur = 0;                         // the active cell

const name = (i) => String.fromCharCode(65 + i % COLS) + (Math.floor(i / COLS) + 1);
const fail = (code) => { throw new Error(code); };

// The text of a number: at most 4 decimals, with no zeros at the end.
function formatNum(v) {
    if (!Number.isFinite(v)) return "#NUM";
    const r = Math.round(v * 10000) / 10000;
    if (Number.isInteger(r)) return r.toFixed(0);
    return r.toFixed(4).replace(/0+$/, "");
}

// Computes a formula: the text after the "=".
function parse(s) {
    let p = 0;
    const peek = () => {
        while (s[p] === " ") p++;
        return p < s.length ? s[p] : "";
    };
    const isDigit = (c) => c >= "0" && c <= "9";
    const isAlpha = (c) => /^[A-Za-z]$/.test(c);

    function expr() {
        let v = term();
        for (;;) {
            const c = peek();
            if (c === "+") { p++; v += term(); }
            else if (c === "-") { p++; v -= term(); }
            else return v;
        }
    }
    function term() {
        let v = factor();
        for (;;) {
            const c = peek();
            if (c === "*") { p++; v *= factor(); }
            else if (c === "/") {
                p++;
                const d = factor();
                if (d === 0) fail("#DIV/0");
                v /= d;
            } else return v;
        }
    }
    function factor() {
        const c = peek();
        if (c === "-") { p++; return -factor(); }
        if (c === "(") {
            p++;
            const v = expr();
            if (peek() !== ")") fail("#ERR");
            p++;
            return v;
        }
        if (isDigit(c) || c === ".") {
            const start = p;
            while (p < s.length && (isDigit(s[p]) || s[p] === ".")) p++;
            const v = Number(s.slice(start, p));
            if (Number.isNaN(v)) fail("#ERR");
            return v;
        }
        if (isAlpha(c)) {
            const start = p;
            while (p < s.length && isAlpha(s[p])) p++;
            if (s.slice(start, p).toUpperCase() === "SUM") return sum();
            p = start;
            const v = compute(cell());
            if (typeof v === "number") return v;
            if (v === undefined) return 0;
            if (typeof v === "string") fail("#VALUE");
            throw v;
        }
        fail("#ERR");
    }
    // Reads a cell name. Gives the index of the cell.
    function cell() {
        const c = peek().toUpperCase();
        if (!isAlpha(c)) fail("#ERR");
        p++;
        const start = p;
        while (p < s.length && isDigit(s[p]) && p - start < 4) p++;
        if (p === start) fail("#ERR");
        const col = c.charCodeAt(0) - 65, row = Number(s.slice(start, p));
        if (col >= COLS || row < 1 || row > ROWS) fail("#REF");
        return (row - 1) * COLS + col;
    }
    // Reads (A1:B3) after the word SUM. Adds the numbers of the block.
    function sum() {
        if (peek() !== "(") fail("#ERR");
        p++;
        const a = cell();
        if (peek() !== ":") fail("#ERR");
        p++;
        const b = cell();
        if (peek() !== ")") fail("#ERR");
        p++;
        const ra = Math.floor(a / COLS), rb = Math.floor(b / COLS);
        let total = 0;
        for (let r = Math.min(ra, rb); r <= Math.max(ra, rb); r++) {
            for (let c = Math.min(a % COLS, b % COLS); c <= Math.max(a % COLS, b % COLS); c++) {
                const v = compute(r * COLS + c);
                if (typeof v === "number") total += v;
                else if (v instanceof Error) throw v;
            }
        }
        return total;
    }

    const v = expr();
    if (peek() !== "") fail("#ERR");
    return v;
}

// The value of a cell. Computes it if the mark is 0.
function compute(i) {
    if (mark[i] === 2) return val[i];
    if (mark[i] === 1) return new Error("#CYCLE");
    mark[i] = 1;
    const t = raw[i].trim();
    let v;
    if (t === "") {
        v = undefined;
    } else if (t[0] === "=") {
        try {
            v = parse(t.slice(1));
        } catch (e) {
            v = e;
        }
    } else {
        v = /^[-+]?(\d+\.?\d*|\.\d+)(e[-+]?\d+)?$/i.test(t) ? Number(t) : t;
    }
    val[i] = v;
    mark[i] = 2;
    return v;
}

// Computes each cell again and updates the text items that changed.
function recalc() {
    mark.fill(0);
    let script = "";
    for (let i = 0; i < N; i++) {
        const v = compute(i);
        const failed = v instanceof Error;
        const right = failed || typeof v === "number";
        const text = failed ? v.message : typeof v === "number" ? formatNum(v) : v === undefined ? "" : v;
        if (text === shown[i]) continue;
        const col = i % COLS, row = Math.floor(i / COLS);
        const x = right ? HW + (col + 1) * CW - 6 : HW + col * CW + 6;
        const y = HH + row * RH + RH / 2;
        const tag = "t_" + name(i);
        script += `.grid coords ${tag} ${x} ${y}\n`;
        script += `.grid itemconfigure ${tag} -anchor ${right ? "e" : "w"} -fill ${failed ? "#dc2626" : "#111827"} -text ${tk.quote(text)}\n`;
        shown[i] = text;
    }
    if (script) tk.eval(script);
}

// Makes a cell the active cell: moves the frame, and puts the text of the
// cell in the formula bar.
function select(i) {
    cur = i;
    const x = HW + (i % COLS) * CW, y = HH + Math.floor(i / COLS) * RH;
    tk.eval(`.grid coords sel ${x} ${y} ${x + CW} ${y + RH}
.bar.cell configure -text ${name(i)}
.bar.formula delete 0 end
.bar.formula insert 0 ${tk.quote(raw[i])}
.bar.formula selection range 0 end
.bar.formula icursor end
focus .bar.formula`);
    const v = val[i];
    const status = v === undefined ? `${name(i)} is empty`
        : `${name(i)} = ${v instanceof Error ? v.message : typeof v === "number" ? formatNum(v) : v}`;
    tk.eval(".status configure -text " + tk.quote(status));
}

// Moves the active cell by a count of columns and rows.
function step(dc, dr) {
    const col = Math.min(Math.max(cur % COLS + dc, 0), COLS - 1);
    const row = Math.min(Math.max(Math.floor(cur / COLS) + dr, 0), ROWS - 1);
    select(row * COLS + col);
}

// Draws the grid, the headers, one text item for each cell, and the frame
// of the active cell.
function build() {
    const w = HW + COLS * CW, h = HH + ROWS * RH;
    let s = `wm title . Spreadsheet
frame .bar
label .bar.cell -width 4 -text A1
entry .bar.formula
pack .bar.cell -side left -padx 4
pack .bar.formula -side left -fill x -expand 1
canvas .grid -width ${w} -height ${h} -background white -highlightthickness 0
label .status -anchor w
pack .bar -fill x -padx 6 -pady 6
pack .grid -padx 6
pack .status -fill x -padx 6 -pady 4
.grid create rectangle 0 0 ${w} ${HH} -fill #f4f5f7 -outline {}
.grid create rectangle 0 0 ${HW} ${h} -fill #f4f5f7 -outline {}
`;
    for (let c = 0; c <= COLS; c++) {
        const x = HW + c * CW;
        s += `.grid create line ${x} 0 ${x} ${h} -fill #d5d9e0\n`;
        if (c < COLS) s += `.grid create text ${x + CW / 2} ${HH / 2} -text ${String.fromCharCode(65 + c)} -fill #5b6472\n`;
    }
    for (let r = 0; r <= ROWS; r++) {
        const y = HH + r * RH;
        s += `.grid create line 0 ${y} ${w} ${y} -fill #d5d9e0\n`;
        if (r < ROWS) s += `.grid create text ${HW / 2} ${y + RH / 2} -text ${r + 1} -fill #5b6472\n`;
    }
    for (let i = 0; i < N; i++) s += `.grid create text 0 0 -tags t_${name(i)}\n`;
    s += ".grid create rectangle 0 0 0 0 -outline #2563eb -width 2 -tags sel\n";
    tk.eval(s);
}

build();
const start = {
    A1: "Item", B1: "Qty", C1: "Price", D1: "Total",
    A2: "Pens", B2: "12", C2: "1.5", D2: "=B2*C2",
    A3: "Paper", B3: "5", C3: "4.25", D3: "=B3*C3",
    A4: "Ink", B4: "2", C4: "19.9", D4: "=B4*C4",
    A5: "Sum", B5: "=SUM(B2:B4)", D5: "=SUM(D2:D4)",
    A6: "Average", D6: "=D5/B5",
};
for (const [cell, text] of Object.entries(start)) {
    raw[(Number(cell.slice(1)) - 1) * COLS + cell.charCodeAt(0) - 65] = text;
}
recalc();

// A click selects the cell under the pointer.
const click = tk.on((x, y) => {
    if (x < HW || y < HH) return;
    const col = Math.floor((x - HW) / CW), row = Math.floor((y - HH) / RH);
    if (col < COLS && row < ROWS) select(row * COLS + col);
});
tk.eval(`bind .grid <Button-1> {${click} %x %y}`);

// Return, Down, Up, and Tab store the text and move. Escape drops the
// edit.
for (const [key, dc, dr, store] of [["Return", 0, 1, true], ["Down", 0, 1, true], ["Up", 0, -1, true], ["Tab", 1, 0, true], ["Escape", 0, 0, false]]) {
    const cmd = tk.on(() => {
        if (store) {
            raw[cur] = tk.eval(".bar.formula get");
            recalc();
        }
        step(dc, dr);
    });
    tk.eval(`bind .bar.formula <${key}> {${cmd}; break}`);
}
select(0);
