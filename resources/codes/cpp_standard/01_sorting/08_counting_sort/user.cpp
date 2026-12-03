#include <algorithm>
#include <vector>

void countingSort(std::vector<int>& arr) {
    if (arr.empty()) return;
    int minV = *std::min_element(arr.begin(), arr.end());
    int maxV = *std::max_element(arr.begin(), arr.end());
    std::vector<int> count(maxV - minV + 1, 0);
    for (int v : arr) count[v - minV]++;
    int idx = 0;
    for (int i = 0; i < static_cast<int>(count.size()); ++i) {
        while (count[i]-- > 0) arr[idx++] = i + minV;
    }
}
