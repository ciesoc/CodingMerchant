#include <vector>

int gcdVal(int a, int b) {
    while (b != 0) {
        int t = a % b; a = b; b = t;
    }
    return a;
}

int gcdArray(std::vector<int>& arr) {
    int cur = arr[0];
    for (int i = 1; i < static_cast<int>(arr.size()); ++i) {
        cur = gcdVal(cur, arr[i]);
        arr[i] = cur;
    }
    return cur;
}
