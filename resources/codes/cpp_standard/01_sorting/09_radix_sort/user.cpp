#include <algorithm>
#include <vector>

void radixSort(std::vector<int>& arr) {
    if (arr.empty()) return;
    int maxV = *std::max_element(arr.begin(), arr.end());
    for (int exp = 1; maxV / exp > 0; exp *= 10) {
        std::vector<int> out(arr.size()), cnt(10, 0);
        for (int v : arr) cnt[(v / exp) % 10]++;
        for (int d = 1; d < 10; ++d) cnt[d] += cnt[d - 1];
        for (int i = static_cast<int>(arr.size()) - 1; i >= 0; --i) {
            out[--cnt[(arr[i] / exp) % 10]] = arr[i];
        }
        arr = out;
    }
}
