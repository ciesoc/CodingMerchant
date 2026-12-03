#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({18, 42, 7, 25, 63, 14, 9});
    int n = static_cast<int>(arr.size());
    int target = n > 2 ? arr[n - 2] : (n > 0 ? arr[0] : 0);
    CM_INIT(arr, "Linear search initialized");
    int found = -1;
    for (int i = 0; i < n; ++i) {
        CM_COMPARE(arr, i, i, {}, "Check arr[i] == target");
        if (arr[i] == target) {
            found = i;
            CM_SORTED(arr, std::vector<int>{i}, "Target found");
            break;
        }
    }
    std::vector<int> fin;
    if (found >= 0) fin.push_back(found);
    CM_DONE(arr, fin, "Linear search complete");
    return 0;
}
