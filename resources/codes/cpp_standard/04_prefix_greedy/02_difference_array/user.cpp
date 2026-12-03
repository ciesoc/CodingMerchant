#include <vector>

void rangeAdd(std::vector<int>& arr, int l, int r, int delta) {
    int n = static_cast<int>(arr.size());
    std::vector<int> diff(n, 0);
    diff[0] = arr[0];
    for (int i = 1; i < n; ++i) diff[i] = arr[i] - arr[i - 1];
    diff[l] += delta;
    if (r + 1 < n) diff[r + 1] -= delta;
    arr[0] = diff[0];
    for (int i = 1; i < n; ++i) arr[i] = arr[i - 1] + diff[i];
}
