#ifndef CM_TRACER_H
#define CM_TRACER_H

#include <cstdlib>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

namespace cm {

inline int& step_counter() {
    static int s = 0;
    return s;
}

inline std::vector<int> read_input(const std::vector<int>& fallback) {
    const char* env = std::getenv("CM_INPUT");
    if (!env || !*env) {
        return fallback;
    }
    std::vector<int> out;
    std::stringstream ss(env);
    std::string item;
    while (std::getline(ss, item, ',')) {
        try {
            if (!item.empty()) {
                out.push_back(std::stoi(item));
            }
        } catch (...) {
        }
    }
    return out.empty() ? fallback : out;
}

inline std::string escape_json(const std::string& s) {
    std::string out;
    out.reserve(s.size());
    for (char c : s) {
        switch (c) {
            case '"': out += "\\\""; break;
            case '\\': out += "\\\\"; break;
            case '\n': out += "\\n"; break;
            case '\r': out += "\\r"; break;
            case '\t': out += "\\t"; break;
            default: out += c; break;
        }
    }
    return out;
}

inline void emit_vec(std::ostringstream& os, const std::vector<int>& v) {
    os << "[";
    for (size_t i = 0; i < v.size(); ++i) {
        if (i > 0) os << ",";
        os << v[i];
    }
    os << "]";
}

struct TreeNode {
    int id;
    int parent;
    std::string side;
    std::string label;
    std::string value;
    std::string state;
    int depth;
};

inline void trace_tree(
    const std::string& type,
    const std::vector<int>& arr,
    const std::string& root_label,
    const std::vector<TreeNode>& nodes,
    int active_id,
    const std::string& message = ""
) {
    int step = ++step_counter();
    std::ostringstream os;
    os << "__CM_TRACE__:{\"step\":" << step
       << ",\"type\":\"" << escape_json(type) << "\""
       << ",\"array\":";
    emit_vec(os, arr);
    os << ",\"active\":[],\"sorted\":[],\"pivot\":-1"
       << ",\"tree\":{\"root_label\":\"" << escape_json(root_label)
       << "\",\"active_id\":" << active_id << ",\"nodes\":[";
    for (size_t i = 0; i < nodes.size(); ++i) {
        if (i > 0) os << ",";
        os << "{\"id\":" << nodes[i].id
           << ",\"parent\":" << nodes[i].parent
           << ",\"side\":\"" << escape_json(nodes[i].side) << "\""
           << ",\"label\":\"" << escape_json(nodes[i].label) << "\""
           << ",\"value\":\"" << escape_json(nodes[i].value) << "\""
           << ",\"state\":\"" << escape_json(nodes[i].state) << "\""
           << ",\"depth\":" << nodes[i].depth << "}";
    }
    os << "]},\"message\":\"" << escape_json(message) << "\"}";
    std::cout << os.str() << "\n";
}

inline void trace(
    const std::string& type,
    const std::vector<int>& arr,
    const std::vector<int>& active = {},
    const std::vector<int>& sorted = {},
    int pivot = -1,
    const std::string& message = ""
) {
    int step = ++step_counter();
    std::ostringstream os;
    os << "__CM_TRACE__:{\"step\":" << step
       << ",\"type\":\"" << escape_json(type) << "\""
       << ",\"array\":";
    emit_vec(os, arr);
    os << ",\"active\":";
    emit_vec(os, active);
    os << ",\"sorted\":";
    emit_vec(os, sorted);
    os << ",\"pivot\":" << pivot
       << ",\"message\":\"" << escape_json(message) << "\"}";
    std::cout << os.str() << "\n";
}

} // namespace cm

inline void CM_INIT(const std::vector<int>& arr, const std::string& msg = "") {
    cm::trace("init", arr, {}, {}, -1, msg);
}

inline void CM_COMPARE(const std::vector<int>& arr, int a, int b, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("compare", arr, {a, b}, sorted, -1, msg);
}

inline void CM_SWAP(const std::vector<int>& arr, int a, int b, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("swap", arr, {a, b}, sorted, -1, msg);
}

inline void CM_SET(const std::vector<int>& arr, int idx, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("set", arr, {idx}, sorted, -1, msg);
}

inline void CM_MARK(const std::vector<int>& arr, int idx, int pivot = -1, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("mark", arr, {idx}, sorted, pivot, msg);
}

inline void CM_SORTED(const std::vector<int>& arr, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("sorted", arr, {}, sorted, -1, msg);
}

inline void CM_DONE(const std::vector<int>& arr, const std::vector<int>& sorted = {}, const std::string& msg = "") {
    cm::trace("done", arr, {}, sorted, -1, msg);
}

#endif // CM_TRACER_H
