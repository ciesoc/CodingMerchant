#include <algorithm>
#include <vector>

void sortColors(std::vector<int>& arr) {
    int lo = 0, mid = 0, hi = static_cast<int>(arr.size()) - 1;
    while (mid <= hi) {
        if (arr[mid] == 0) {
            std::swap(arr[lo++], arr[mid++]);
        } else if (arr[mid] == 1) {
            ++mid;
        } else {
            std::swap(arr[mid], arr[hi--]);
        }
    }
}
