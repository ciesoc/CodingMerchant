#include <algorithm>
#include <vector>

bool canJump(const std::vector<int>& nums) {
    int farthest = 0, n = static_cast<int>(nums.size());
    for (int i = 0; i < n; ++i) {
        if (i > farthest) return false;
        farthest = std::max(farthest, i + nums[i]);
    }
    return true;
}
