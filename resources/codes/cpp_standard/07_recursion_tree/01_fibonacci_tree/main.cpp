#include <string>
#include <vector>
#include "cm_tracer.h"

static int fibTrace(
    int val,
    int parentId,
    const std::string& side,
    int depth,
    int rootN,
    std::vector<cm::TreeNode>& nodes
) {
    int id = static_cast<int>(nodes.size());
    nodes.push_back(cm::TreeNode{
        id, parentId, side, "fib(" + std::to_string(val) + ")", "", "active", depth
    });
    std::string rootLbl = "fib(" + std::to_string(rootN) + ")";
    if (id == 0) {
        cm::trace_tree("init", {val}, rootLbl, nodes, id, "Start Fibonacci recursion tree");
    }
    nodes[id].state = "active";
    cm::trace_tree("compare", {val}, rootLbl, nodes, id, "Enter fib(" + std::to_string(val) + "): check n <= 1");
    if (val <= 1) {
        nodes[id].state = "base";
        nodes[id].value = std::to_string(val);
        cm::trace_tree("sorted", {val}, rootLbl, nodes, id, "Base case fib(" + std::to_string(val) + ") = " + std::to_string(val));
        return val;
    }
    nodes[id].state = "pending";
    cm::trace_tree("mark", {val}, rootLbl, nodes, id, "Call left fib(" + std::to_string(val - 1) + ")");
    int left = fibTrace(val - 1, id, "L", depth + 1, rootN, nodes);

    nodes[id].state = "pending";
    cm::trace_tree("mark", {val, left}, rootLbl, nodes, id, "Call right fib(" + std::to_string(val - 2) + ")");
    int right = fibTrace(val - 2, id, "R", depth + 1, rootN, nodes);

    int res = left + right;
    nodes[id].state = "done";
    nodes[id].value = std::to_string(res);
    cm::trace_tree("set", {res}, rootLbl, nodes, id, "fib(" + std::to_string(val) + ") = " + std::to_string(res));
    return res;
}

int main() {
    std::vector<int> in = cm::read_input({5});
    int n = in.empty() ? 5 : in[0];
    if (n < 0) n = 0;
    if (n > 6) n = 6;
    std::vector<cm::TreeNode> nodes;
    int ans = fibTrace(n, -1, "", 0, n, nodes);
    cm::trace_tree("done", {ans}, "fib(" + std::to_string(n) + ")", nodes, 0, "Done: fib(" + std::to_string(n) + ") = " + std::to_string(ans));
    return 0;
}
