#include <algorithm>
#include <vector>

void reverseArray(std::vector<int>& arr) {
    int l = 0, r = static_cast<int>(arr.size()) - 1;
    while (l < r) {
        std::swap(arr[l], arr[r]);
        ++l;
        --r;
    }
}
