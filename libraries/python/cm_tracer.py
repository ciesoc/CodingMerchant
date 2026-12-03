import json
import os

_step_counter = 0


def read_input(fallback):
    raw = os.environ.get("CM_INPUT", "").strip()
    if not raw:
        return list(fallback)
    out = []
    for part in raw.split(","):
        part = part.strip()
        if not part:
            continue
        try:
            out.append(int(part))
        except ValueError:
            pass
    return out if out else list(fallback)


def trace(step_type, arr, active=None, sorted_idx=None, pivot=-1, message="", vars_dict=None):
    global _step_counter
    _step_counter += 1
    payload = {
        "step": _step_counter,
        "type": step_type,
        "array": [int(x) for x in arr],
        "active": [int(x) for x in (active or [])],
        "sorted": [int(x) for x in (sorted_idx or [])],
        "pivot": int(pivot),
        "message": str(message),
    }
    if vars_dict:
        payload["vars"] = vars_dict
    print("__CM_TRACE__:" + json.dumps(payload, separators=(",", ":")))


def CM_INIT(arr, msg="", vars_dict=None):
    trace("init", arr, [], [], -1, msg, vars_dict)


def CM_COMPARE(arr, a, b, sorted_idx=None, msg="", vars_dict=None):
    trace("compare", arr, [a, b], sorted_idx, -1, msg, vars_dict)


def CM_SWAP(arr, a, b, sorted_idx=None, msg="", vars_dict=None):
    trace("swap", arr, [a, b], sorted_idx, -1, msg, vars_dict)


def CM_SET(arr, idx, sorted_idx=None, msg="", vars_dict=None):
    trace("set", arr, [idx], sorted_idx, -1, msg, vars_dict)


def CM_MARK(arr, idx, pivot=-1, sorted_idx=None, msg="", vars_dict=None):
    act = [idx] if idx is not None and idx >= 0 else []
    trace("mark", arr, act, sorted_idx, pivot, msg, vars_dict)


def CM_SORTED(arr, sorted_idx=None, msg="", vars_dict=None):
    trace("sorted", arr, [], sorted_idx, -1, msg, vars_dict)


def CM_DONE(arr, sorted_idx=None, msg="", vars_dict=None):
    trace("done", arr, [], sorted_idx, -1, msg, vars_dict)
