#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> nums = cm::read_input({4, 5, 2, 10, 8, 12, 3});
    int n = static_cast<int>(nums.size());
    std::vector<int> ans(n, -1), st, resolved;
    CM_INIT(ans, "Monotonic Stack: Next Greater (-1 if none)");
    for (int i = 0; i < n; ++i) {
        CM_MARK(ans, i, i, resolved, "Process nums[i]");
        while (!st.empty() && nums[i] > nums[st.back()]) {
            int top = st.back(); st.pop_back();
            CM_COMPARE(ans, top, i, resolved, "nums[i] > nums[top]");
            ans[top] = nums[i];
            resolved.push_back(top);
            CM_SET(ans, top, resolved, "Resolved ans[top]");
        }
        st.push_back(i);
    }
    CM_DONE(ans, resolved, "Next Greater Element complete");
    return 0;
}
