#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({48, 36, 60, 24, 84, 18});
    int n = static_cast<int>(arr.size());
    CM_INIT(arr, "Euclidean GCD Reduction");
    int cur = n > 0 ? (arr[0] < 0 ? -arr[0] : arr[0]) : 0;
    std::vector<int> sorted;
    if (n > 0) sorted.push_back(0);
    for (int i = 1; i < n; ++i) {
        int a = cur, b = arr[i] < 0 ? -arr[i] : arr[i];
        CM_COMPARE(arr, i - 1, i, sorted, "Compute gcd(cur, arr[i])");
        while (b != 0) { int t = a % b; a = b; b = t; }
        cur = a;
        arr[i] = cur;
        sorted.push_back(i);
        CM_SET(arr, i, sorted, "Prefix GCD updated");
    }
    CM_DONE(arr, sorted, "Array GCD complete");
    return 0;
}
