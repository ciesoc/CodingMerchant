#include <algorithm>
#include <vector>

void cocktailSort(std::vector<int>& arr) {
    int left = 0, right = static_cast<int>(arr.size()) - 1;
    bool swapped = true;
    while (swapped && left < right) {
        swapped = false;
        for (int i = left; i < right; ++i) {
            if (arr[i] > arr[i + 1]) {
                std::swap(arr[i], arr[i + 1]);
                swapped = true;
            }
        }
        --right;
        if (!swapped) break;
        swapped = false;
        for (int i = right; i > left; --i) {
            if (arr[i - 1] > arr[i]) {
                std::swap(arr[i - 1], arr[i]);
                swapped = true;
            }
        }
        ++left;
    }
}
