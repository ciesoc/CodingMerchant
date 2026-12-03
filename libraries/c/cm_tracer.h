#ifndef CM_C_TRACER_H
#define CM_C_TRACER_H

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static int cm_step_counter = 0;

static int cm_read_input(int *out, int max_n, const int *fallback, int fb_n) {
    const char *env = getenv("CM_INPUT");
    int count = 0;
    if (env && *env) {
        char buf[4096];
        strncpy(buf, env, sizeof(buf) - 1);
        buf[sizeof(buf) - 1] = '\0';
        char *tok = strtok(buf, ",");
        while (tok && count < max_n) {
            char *endp = NULL;
            long val = strtol(tok, &endp, 10);
            if (endp != tok) {
                out[count++] = (int)val;
            }
            tok = strtok(NULL, ",");
        }
    }
    if (count == 0) {
        int lim = fb_n < max_n ? fb_n : max_n;
        for (int i = 0; i < lim; ++i) {
            out[i] = fallback[i];
        }
        return lim;
    }
    return count;
}

static void cm_print_json_str(const char *s) {
    putchar('"');
    if (s) {
        for (; *s; ++s) {
            switch (*s) {
                case '"':  fputs("\\\"", stdout); break;
                case '\\': fputs("\\\\", stdout); break;
                case '\n': fputs("\\n", stdout); break;
                case '\r': fputs("\\r", stdout); break;
                case '\t': fputs("\\t", stdout); break;
                default:   putchar(*s); break;
            }
        }
    }
    putchar('"');
}

static void cm_print_int_arr(const int *arr, int n) {
    putchar('[');
    for (int i = 0; i < n; ++i) {
        if (i > 0) putchar(',');
        printf("%d", arr[i]);
    }
    putchar(']');
}

static void cm_trace(
    const char *type,
    const int *arr, int n,
    const int *active, int na,
    const int *sorted, int ns,
    int pivot,
    const char *message
) {
    cm_step_counter++;
    printf("__CM_TRACE__:{\"step\":%d,\"type\":", cm_step_counter);
    cm_print_json_str(type);
    fputs(",\"array\":", stdout);
    cm_print_int_arr(arr, n);
    fputs(",\"active\":", stdout);
    cm_print_int_arr(active, na);
    fputs(",\"sorted\":", stdout);
    cm_print_int_arr(sorted, ns);
    printf(",\"pivot\":%d,\"message\":", pivot);
    cm_print_json_str(message);
    fputs("}\n", stdout);
}

static void CM_INIT(const int *arr, int n, const char *msg) {
    cm_trace("init", arr, n, NULL, 0, NULL, 0, -1, msg);
}

static void CM_COMPARE(const int *arr, int n, int a, int b, const int *sorted, int ns, const char *msg) {
    int act[2] = {a, b};
    cm_trace("compare", arr, n, act, 2, sorted, ns, -1, msg);
}

static void CM_SWAP(const int *arr, int n, int a, int b, const int *sorted, int ns, const char *msg) {
    int act[2] = {a, b};
    cm_trace("swap", arr, n, act, 2, sorted, ns, -1, msg);
}

static void CM_SET(const int *arr, int n, int idx, const int *sorted, int ns, const char *msg) {
    int act[1] = {idx};
    cm_trace("set", arr, n, act, 1, sorted, ns, -1, msg);
}

static void CM_MARK(const int *arr, int n, int idx, int pivot, const int *sorted, int ns, const char *msg) {
    int act[1] = {idx};
    int na = idx >= 0 ? 1 : 0;
    cm_trace("mark", arr, n, act, na, sorted, ns, pivot, msg);
}

static void CM_SORTED(const int *arr, int n, const int *sorted, int ns, const char *msg) {
    cm_trace("sorted", arr, n, NULL, 0, sorted, ns, -1, msg);
}

static void CM_DONE(const int *arr, int n, const int *sorted, int ns, const char *msg) {
    cm_trace("done", arr, n, NULL, 0, sorted, ns, -1, msg);
}

#endif
