// Package tk is the binding of the wasm interface `tk` (tk.wit) for Go.
// Each type is a handle of the host, and each method is one import of
// raw.go, which tools/gen.py writes. The package adds the table of the
// callbacks: a function gets a number, and the export app_event runs it.
//
// A constructor gets the parent and an Opts struct. A field with the zero
// value sets no option.
package tk

// Color is 0xRRGGBBAA. The zero value sets no option.
type Color uint32

// NoColor is the empty color of Tk.
const NoColor Color = 0x100

// RGB gives the color of 0xRRGGBB.
func RGB(v uint32) Color { return Color(v<<8 | 0xff) }

// Event is the event of the callback that runs. Each method reads one
// field from the host.
type Event struct{}

func (Event) X() int      { return int(rawEventX()) }
func (Event) Y() int      { return int(rawEventY()) }
func (Event) RootX() int  { return int(rawEventRootX()) }
func (Event) RootY() int  { return int(rawEventRootY()) }
func (Event) Button() int { return int(rawEventButton()) }
func (Event) Delta() int  { return int(rawEventDelta()) }

// Key gives the keysym of a key event, such as Return.
func (Event) Key() string { return rawEventKey() }

type callback struct {
	f    func(Event)
	once bool
}

var callbacks []callback

// register puts a callback in the table. It gives its number.
func register(f func(Event), once bool) int32 {
	callbacks = append(callbacks, callback{f, once})
	return int32(len(callbacks) - 1)
}

// appEvent is the export app_event. The host calls it for each callback.
//
//go:wasmexport app_event
func appEvent(id int32) {
	if int(id) >= len(callbacks) || callbacks[id].f == nil {
		return
	}
	f := callbacks[id].f
	if callbacks[id].once {
		callbacks[id].f = nil
	}
	f(Event{})
}

// Opts has the options of a widget. A field with the zero value sets no
// option. SetInt and the other setters set an option to a zero value.
type Opts struct {
	ID           string // a name for check scripts and tools
	Text         string
	Width        int
	Height       int
	Background   Color
	Foreground   Color
	Anchor       Anchor
	State        State
	Justify      Justify
	Relief       Relief
	Font         Font
	TextVariable Var
	Variable     Var
	Value        string
	Command      func() // for a button, a checkbutton, a radiobutton, or a scale
}

// Pack has the options of the method Pack.
type Pack struct {
	Side   Side
	Fill   Fill
	Expand bool
	PadX   int
	PadY   int
}

// Grid has the options of the method Grid. Sticky has the bits StickyN to
// StickyW.
type Grid struct {
	Row, Column         int
	RowSpan, ColumnSpan int
	Sticky              int32
	PadX, PadY          int
}

// Place has the options of the method Place. A width or a height of 0
// keeps the natural size.
type Place struct {
	X, Y, Width, Height int
}

// Parent is a widget that can have widgets in it.
type Parent interface{ Handle() int32 }

// Widget is a widget of each class. The typed widgets have its methods.
type Widget struct{ h int32 }

// Root gives the main window.
func Root() Widget { return Widget{rawRoot()} }

// Handle gives the handle of the host.
func (w Widget) Handle() int32 { return w.h }

// Configure sets the options that are not zero.
func (w Widget) Configure(o Opts) {
	if o.ID != "" {
		rawSetId(w.h, o.ID)
	}
	if o.Text != "" {
		rawSetStr(w.h, OptText, o.Text)
	}
	if o.Width != 0 {
		rawSetInt(w.h, OptWidth, int32(o.Width))
	}
	if o.Height != 0 {
		rawSetInt(w.h, OptHeight, int32(o.Height))
	}
	if o.Background != 0 {
		rawSetColor(w.h, OptBackground, uint32(o.Background))
	}
	if o.Foreground != 0 {
		rawSetColor(w.h, OptForeground, uint32(o.Foreground))
	}
	if o.Anchor != 0 {
		rawSetInt(w.h, OptAnchor, int32(o.Anchor))
	}
	if o.State != 0 {
		rawSetInt(w.h, OptState, int32(o.State))
	}
	if o.Justify != 0 {
		rawSetInt(w.h, OptJustify, int32(o.Justify))
	}
	if o.Relief != 0 {
		rawSetInt(w.h, OptRelief, int32(o.Relief))
	}
	if o.Font.h != 0 {
		rawSetFont(w.h, o.Font.h)
	}
	if o.TextVariable.h != 0 {
		rawSetVar(w.h, OptTextvariable, o.TextVariable.h)
	}
	if o.Variable.h != 0 {
		rawSetVar(w.h, OptVariable, o.Variable.h)
	}
	if o.Value != "" {
		rawSetStr(w.h, OptValue, o.Value)
	}
	if o.Command != nil {
		f := o.Command
		rawOnCommand(w.h, register(func(Event) { f() }, false))
	}
}

func (w Widget) SetText(v string)        { rawSetStr(w.h, OptText, v) }
func (w Widget) SetBackground(c Color)   { rawSetColor(w.h, OptBackground, uint32(c)) }
func (w Widget) SetState(s State)        { rawSetInt(w.h, OptState, int32(s)) }
func (w Widget) SetStr(o Opt, v string)  { rawSetStr(w.h, o, v) }
func (w Widget) SetInt(o Opt, v int)     { rawSetInt(w.h, o, int32(v)) }
func (w Widget) SetF64(o Opt, v float64) { rawSetF64(w.h, o, v) }
func (w Widget) SetBool(o Opt, v bool)   { rawSetBool(w.h, o, v) }
func (w Widget) SetColor(o Opt, c Color) { rawSetColor(w.h, o, uint32(c)) }
func (w Widget) GetStr(o Opt) string     { return rawGetStr(w.h, o) }
func (w Widget) GetInt(o Opt) int        { return int(rawGetInt(w.h, o)) }
func (w Widget) GetF64(o Opt) float64    { return rawGetF64(w.h, o) }
func (w Widget) GetBool(o Opt) bool      { return rawGetBool(w.h, o) }
func (w Widget) Pack(p Pack)             { rawPack(w.h, p.Side, p.Fill, p.Expand, int32(p.PadX), int32(p.PadY)) }
func (w Widget) Place(p Place) {
	rawPlace(w.h, int32(p.X), int32(p.Y), int32(p.Width), int32(p.Height))
}
func (w Widget) GridColumn(index, weight int) {
	rawGridColumnconfigure(w.h, int32(index), int32(weight))
}
func (w Widget) GridRow(index, weight int) { rawGridRowconfigure(w.h, int32(index), int32(weight)) }
func (w Widget) Focus()                    { rawFocus(w.h) }

// Destroy destroys the widget and each widget in it.
func (w Widget) Destroy() { rawDestroy(w.h) }

// SetTitle sets the title of the window of a toplevel.
func (w Widget) SetTitle(title string) { rawWindowTitle(w.h, title) }

// SetGeometry sets the size of the window of a toplevel.
func (w Widget) SetGeometry(width, height int) { rawWindowGeometry(w.h, int32(width), int32(height)) }

func (w Widget) Grid(g Grid) {
	rawGrid(w.h, int32(g.Row), int32(g.Column), int32(g.RowSpan), int32(g.ColumnSpan), g.Sticky, int32(g.PadX), int32(g.PadY))
}

// Bind runs a function for an event.
func (w Widget) Bind(e EventKind, f func(Event)) { rawBind(w.h, e, register(f, false)) }

// BindKey runs a function for a key, by its keysym such as Return.
func (w Widget) BindKey(key string, f func(Event)) { rawBindKey(w.h, key, register(f, false), false) }

// BindKeyOnly runs a function for a key. No later binding of the key runs.
func (w Widget) BindKeyOnly(key string, f func(Event)) {
	rawBindKey(w.h, key, register(f, false), true)
}

// BindSequence runs a function for a Tk event pattern, such as <Control-z>.
func (w Widget) BindSequence(sequence string, f func(Event)) {
	rawBindSequence(w.h, sequence, register(f, false), false)
}

// make_ configures a new widget.
func make_(h int32, opts []Opts) Widget {
	w := Widget{h}
	for _, o := range opts {
		w.Configure(o)
	}
	return w
}

type (
	Frame       struct{ Widget }
	Label       struct{ Widget }
	Button      struct{ Widget }
	Entry       struct{ Widget }
	Checkbutton struct{ Widget }
	Radiobutton struct{ Widget }
	Scale       struct{ Widget }
	Listbox     struct{ Widget }
	Text        struct{ Widget }
	Canvas      struct{ Widget }
	Toplevel    struct{ Widget }
	Scrollbar   struct{ Widget }
)

func NewFrame(p Parent, o ...Opts) Frame   { return Frame{make_(rawFrame(p.Handle()), o)} }
func NewLabel(p Parent, o ...Opts) Label   { return Label{make_(rawLabel(p.Handle()), o)} }
func NewButton(p Parent, o ...Opts) Button { return Button{make_(rawButton(p.Handle()), o)} }
func NewEntry(p Parent, o ...Opts) Entry   { return Entry{make_(rawEntry(p.Handle()), o)} }
func NewCheckbutton(p Parent, o ...Opts) Checkbutton {
	return Checkbutton{make_(rawCheckbutton(p.Handle()), o)}
}
func NewRadiobutton(p Parent, o ...Opts) Radiobutton {
	return Radiobutton{make_(rawRadiobutton(p.Handle()), o)}
}
func NewScale(p Parent, o ...Opts) Scale       { return Scale{make_(rawScale(p.Handle()), o)} }
func NewListbox(p Parent, o ...Opts) Listbox   { return Listbox{make_(rawListbox(p.Handle()), o)} }
func NewText(p Parent, o ...Opts) Text         { return Text{make_(rawText(p.Handle()), o)} }
func NewCanvas(p Parent, o ...Opts) Canvas     { return Canvas{make_(rawCanvas(p.Handle()), o)} }
func NewToplevel(p Parent, o ...Opts) Toplevel { return Toplevel{make_(rawToplevel(p.Handle()), o)} }
func NewScrollbar(p Parent, o ...Opts) Scrollbar {
	return Scrollbar{make_(rawScrollbar(p.Handle()), o)}
}

// The methods of an entry. An index of -1 is the end.

func (e Entry) Get() string                { return rawEntryGet(e.h) }
func (e Entry) Set(value string)           { rawEntrySet(e.h, value) }
func (e Entry) Insert(index int, v string) { rawEntryInsert(e.h, int32(index), v) }
func (e Entry) Delete(first, last int)     { rawEntryDelete(e.h, int32(first), int32(last)) }
func (e Entry) Select(first, last int)     { rawEntrySelect(e.h, int32(first), int32(last)) }
func (e Entry) Cursor(index int)           { rawEntryCursor(e.h, int32(index)) }

// The methods of a listbox. An index of -1 is the end.

func (l Listbox) Insert(index int, v string) { rawListboxInsert(l.h, int32(index), v) }
func (l Listbox) Delete(first, last int)     { rawListboxDelete(l.h, int32(first), int32(last)) }
func (l Listbox) Size() int                  { return int(rawListboxSize(l.h)) }

// Selection gives the first selected index, or -1.
func (l Listbox) Selection() int { return int(rawListboxSelection(l.h)) }

// Insert adds text at the end.
func (t Text) Insert(v string) { rawTextInsert(t.h, v) }
func (t Text) Get() string     { return rawTextGet(t.h) }

// Clear deletes all the text.
func (t Text) Clear() { rawTextDelete(t.h) }

func (s Scale) SetRange(from, to float64) {
	rawSetF64(s.h, OptFrom, from)
	rawSetF64(s.h, OptTo, to)
}
func (s Scale) SetOrient(o Orient) { rawSetInt(s.h, OptOrient, int32(o)) }
func (s Scale) Get() float64       { return rawScaleGet(s.h) }
func (s Scale) Set(v float64)      { rawScaleSet(s.h, v) }

// Attach connects the scrollbar and the view of a widget.
func (s Scrollbar) Attach(target Parent, vertical bool) {
	rawScrollbarAttach(s.h, target.Handle(), vertical)
}

// Var is a Tcl variable of the host, for the options TextVariable and
// Variable.
type Var struct{ h int32 }

func NewVar() Var          { return Var{rawVariableNew()} }
func (v Var) Set(s string) { rawVariableSet(v.h, s) }
func (v Var) Get() string  { return rawVariableGet(v.h) }
func (v Var) Free()        { rawVariableFree(v.h) }

// Font is a font of the host.
type Font struct{ h int32 }

func NewFont(family string, size int, bold bool) Font {
	return Font{rawFontNew(family, int32(size), bold)}
}
func (f Font) Free() { rawFontFree(f.h) }

// Timer is a timer of After.
type Timer struct{ h int32 }

func (t Timer) Cancel() { rawAfterCancel(t.h) }

// After runs a function one time after a count of milliseconds.
func After(ms int, f func()) Timer {
	return Timer{rawAfter(int32(ms), register(func(Event) { f() }, true))}
}

// Update handles the pending events and draws.
func Update() { rawUpdate() }

// Log writes a line to the standard error of the host.
func Log(message string) { rawLog(message) }

// Call runs a Tk command from a list of words, for a command that the
// interface does not have. No word goes through the Tcl parser.
func Call(words ...string) string { return rawCall(words) }

// ItemOpts has the options of a canvas item. A field with the zero value
// sets no option.
type ItemOpts struct {
	ID      string // a name for check scripts and tools
	Fill    Color
	Outline Color
	Width   float64
	Text    string
	Anchor  Anchor
	State   State
	Dash    int // the length of the dashes of the outline
}

// Item is an item of a canvas.
type Item struct{ c, i int32 }

func (c Canvas) item(i int32, opts []ItemOpts) Item {
	it := Item{c.h, i}
	for _, o := range opts {
		it.Configure(o)
	}
	return it
}

func (c Canvas) CreateRect(x1, y1, x2, y2 float64, o ...ItemOpts) Item {
	return c.item(rawCanvasRect(c.h, x1, y1, x2, y2), o)
}

func (c Canvas) CreateOval(x1, y1, x2, y2 float64, o ...ItemOpts) Item {
	return c.item(rawCanvasOval(c.h, x1, y1, x2, y2), o)
}

// CreateLine makes a line through the points x1 y1 x2 y2 and more.
func (c Canvas) CreateLine(points []float64, o ...ItemOpts) Item {
	return c.item(rawCanvasLine(c.h, points), o)
}

func (c Canvas) CreateText(x, y float64, text string, o ...ItemOpts) Item {
	return c.item(rawCanvasText(c.h, x, y, text), o)
}

// FindClosest gives the top item that is nearest to a point. The second
// result is false when the canvas has no item.
func (c Canvas) FindClosest(x, y float64) (Item, bool) {
	i := rawCanvasFindClosest(c.h, x, y)
	return Item{c.h, i}, i != 0
}

// Configure sets the options that are not zero.
func (it Item) Configure(o ItemOpts) {
	if o.ID != "" {
		rawItemSetId(it.c, it.i, o.ID)
	}
	if o.Fill != 0 {
		rawItemSetColor(it.c, it.i, OptFill, uint32(o.Fill))
	}
	if o.Outline != 0 {
		rawItemSetColor(it.c, it.i, OptOutline, uint32(o.Outline))
	}
	if o.Width != 0 {
		rawItemSetF64(it.c, it.i, OptWidth, o.Width)
	}
	if o.Text != "" {
		rawItemSetStr(it.c, it.i, OptText, o.Text)
	}
	if o.Anchor != 0 {
		rawItemSetInt(it.c, it.i, OptAnchor, int32(o.Anchor))
	}
	if o.State != 0 {
		rawItemSetInt(it.c, it.i, OptState, int32(o.State))
	}
	if o.Dash != 0 {
		rawItemSetInt(it.c, it.i, OptDash, int32(o.Dash))
	}
}

func (it Item) SetFill(c Color)             { rawItemSetColor(it.c, it.i, OptFill, uint32(c)) }
func (it Item) SetText(v string)            { rawItemSetStr(it.c, it.i, OptText, v) }
func (it Item) SetAnchor(a Anchor)          { rawItemSetInt(it.c, it.i, OptAnchor, int32(a)) }
func (it Item) SetState(s State)            { rawItemSetInt(it.c, it.i, OptState, int32(s)) }
func (it Item) SetStr(o Opt, v string)      { rawItemSetStr(it.c, it.i, o, v) }
func (it Item) SetInt(o Opt, v int)         { rawItemSetInt(it.c, it.i, o, int32(v)) }
func (it Item) SetF64(o Opt, v float64)     { rawItemSetF64(it.c, it.i, o, v) }
func (it Item) SetColor(o Opt, c Color)     { rawItemSetColor(it.c, it.i, o, uint32(c)) }
func (it Item) GetStr(o Opt) string         { return rawItemGetStr(it.c, it.i, o) }
func (it Item) Coords() []float64           { return rawItemCoordsGet(it.c, it.i) }
func (it Item) SetCoords(points ...float64) { rawItemCoordsSet(it.c, it.i, points) }
func (it Item) Move(dx, dy float64)         { rawItemMove(it.c, it.i, dx, dy) }
func (it Item) Delete()                     { rawItemDelete(it.c, it.i) }
func (it Item) Raise()                      { rawItemRaise(it.c, it.i) }
func (it Item) Lower()                      { rawItemLower(it.c, it.i) }

// Bind runs a function for an event on the item.
func (it Item) Bind(e EventKind, f func(Event)) { rawItemBind(it.c, it.i, e, register(f, false)) }
