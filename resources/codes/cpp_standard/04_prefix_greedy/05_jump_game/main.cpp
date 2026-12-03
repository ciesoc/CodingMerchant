#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({2, 3, 1, 1, 4, 2, 1});
    int n = static_cast<int>(arr.size());
    CM_INIT(arr, "Jump Game Greedy Reachability");
    int farthest = 0;
    std::vector<int> reached;
    bool ok = true;
    for (int i = 0; i < n; ++i) {
        CM_COMPARE(arr, i, i, reached, "Inspect jump capacity at i");
        if (i > farthest) {
            ok = false;
            CM_MARK(arr, i, farthest, reached, "Cannot reach index i");
            break;
        }
        reached.push_back(i);
        if (i + arr[i] > farthest) {
            farthest = i + arr[i];
            if (farthest >= n) farthest = n - 1;
            CM_MARK(arr, farthest, farthest, reached, "Extend farthest reach");
        }
    }
    if (ok) {
        reached.resize(n);
        for (int i = 0; i < n; ++i) reached[i] = i;
    }
    CM_DONE(arr, reached, "Jump Game complete");
    return 0;
}
