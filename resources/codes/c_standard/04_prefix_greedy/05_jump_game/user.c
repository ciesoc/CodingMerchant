#include <stdbool.h>

bool canJump(const int nums[], int n) {
    int farthest = 0;
    for (int i = 0; i < n; ++i) {
        if (i > farthest) return false;
        if (i + nums[i] > farthest) farthest = i + nums[i];
    }
    return true;
}
