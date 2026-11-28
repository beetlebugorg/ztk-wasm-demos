// The JavaScript runtime of the demos: QuickJS with the wasm interface
// `tk` (tk.wit). raw.c has one function of the object __tk for each
// import. The build puts the text of raw.js and tk.js, and of one app, in
// the arrays tk_js and app_js. app_init runs the two scripts. app_event
// calls the JavaScript function __dispatch with the callback.
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "quickjs.h"

void raw_init(JSContext *c);
__attribute__((import_module("tk"), import_name("log"))) void imp_log(const char *message_ptr, int message_len);

extern const char tk_js[], app_js[];
extern const int tk_js_len, app_js_len;

static JSContext *ctx;

// QuickJS stops the program when the monotonic clock fails, and the host
// gives no clock. The build compiles cutils.c with this function in the
// place of clock_gettime: a counter that steps 1 ms for each call.
int demo_clock_gettime(clockid_t id, struct timespec *t) {
    static long long ms;
    ms++;
    t->tv_sec = ms / 1000;
    t->tv_nsec = (ms % 1000) * 1000000;
    return 0;
}

// Logs the pending exception of a failed call, and frees the value.
static void done(JSValue v) {
    if (JS_IsException(v)) {
        JSValue e = JS_GetException(ctx);
        const char *text = JS_ToCString(ctx, e);
        if (text) {
            imp_log(text, (int)strlen(text));
            JS_FreeCString(ctx, text);
        }
        JS_FreeValue(ctx, e);
    }
    JS_FreeValue(ctx, v);
}

__attribute__((export_name("app_init"))) void app_init(void) {
    JSRuntime *rt = JS_NewRuntime();
    // The engine of the host has the limit of the stack.
    JS_SetMaxStackSize(rt, 0);
    ctx = JS_NewContext(rt);
    raw_init(ctx);
    done(JS_Eval(ctx, tk_js, tk_js_len, "tk.js", JS_EVAL_TYPE_GLOBAL));
    done(JS_Eval(ctx, app_js, app_js_len, "app.js", JS_EVAL_TYPE_GLOBAL));
}

__attribute__((export_name("app_event"))) void app_event(int id) {
    JSValue global = JS_GetGlobalObject(ctx);
    JSValue f = JS_GetPropertyStr(ctx, global, "__dispatch");
    JSValue arg = JS_NewInt32(ctx, id);
    done(JS_Call(ctx, f, global, 1, &arg));
    JS_FreeValue(ctx, f);
    JS_FreeValue(ctx, global);
}
