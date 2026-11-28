// The JavaScript runtime of the demos: QuickJS with the ABI of
// docs/abi.md. The build puts the text of tk.js and of one app in the
// arrays tk_js and app_js. app_init runs the two scripts. app_event calls
// the JavaScript function __dispatch with the id and the arguments.
#include <stdlib.h>
#include <string.h>
#include "quickjs.h"

__attribute__((import_module("env"), import_name("tk_eval"))) int tk_eval(const char *ptr, int len);
__attribute__((import_module("env"), import_name("tk_result"))) int tk_result(char *ptr, int cap);
__attribute__((import_module("env"), import_name("tk_log"))) void tk_log(const char *ptr, int len);

extern const char tk_js[], app_js[];
extern const int tk_js_len, app_js_len;

static JSContext *ctx;

// QuickJS stops the program when the monotonic clock fails, and the host
// gives no clock. The build compiles cutils.c with this function in the
// place of clock_gettime: a counter that steps 1 ms for each call.
#include <time.h>
int demo_clock_gettime(clockid_t id, struct timespec *t) {
    static long long ms;
    ms++;
    t->tv_sec = ms / 1000;
    t->tv_nsec = (ms % 1000) * 1000000;
    return 0;
}

// Reads the text that the host keeps: len bytes.
static JSValue kept(JSContext *c, int len) {
    char *buf = malloc(len + 1);
    int n = tk_result(buf, len);
    JSValue v = JS_NewStringLen(c, buf, n);
    free(buf);
    return v;
}

// __tk_eval(text): runs a Tcl command. Gives the result, or throws an
// Error with the message of Tcl.
static JSValue js_eval(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
    size_t len;
    const char *cmd = JS_ToCStringLen(c, &len, argv[0]);
    if (!cmd) return JS_EXCEPTION;
    int n = tk_eval(cmd, (int)len);
    JS_FreeCString(c, cmd);
    if (n >= 0) return kept(c, n);
    JSValue err = JS_NewError(c);
    JS_SetPropertyStr(c, err, "message", kept(c, -(n + 1)));
    return JS_Throw(c, err);
}

// __tk_log(text): writes a line to the standard error of the host.
static JSValue js_log(JSContext *c, JSValueConst self, int argc, JSValueConst *argv) {
    size_t len;
    const char *text = JS_ToCStringLen(c, &len, argv[0]);
    if (!text) return JS_EXCEPTION;
    tk_log(text, (int)len);
    JS_FreeCString(c, text);
    return JS_UNDEFINED;
}

// Logs the pending exception of a failed call, and frees the value.
static void done(JSValue v) {
    if (JS_IsException(v)) {
        JSValue e = JS_GetException(ctx);
        const char *text = JS_ToCString(ctx, e);
        if (text) {
            tk_log(text, (int)strlen(text));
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
    JSValue global = JS_GetGlobalObject(ctx);
    JS_SetPropertyStr(ctx, global, "__tk_eval", JS_NewCFunction(ctx, js_eval, "__tk_eval", 1));
    JS_SetPropertyStr(ctx, global, "__tk_log", JS_NewCFunction(ctx, js_log, "__tk_log", 1));
    JS_FreeValue(ctx, global);
    done(JS_Eval(ctx, tk_js, tk_js_len, "tk.js", JS_EVAL_TYPE_GLOBAL));
    done(JS_Eval(ctx, app_js, app_js_len, "app.js", JS_EVAL_TYPE_GLOBAL));
}

__attribute__((export_name("app_event"))) void app_event(int id, int len) {
    JSValue global = JS_GetGlobalObject(ctx);
    JSValue f = JS_GetPropertyStr(ctx, global, "__dispatch");
    JSValue args[2] = { JS_NewInt32(ctx, id), kept(ctx, len) };
    done(JS_Call(ctx, f, global, 2, args));
    JS_FreeValue(ctx, args[1]);
    JS_FreeValue(ctx, f);
    JS_FreeValue(ctx, global);
}
