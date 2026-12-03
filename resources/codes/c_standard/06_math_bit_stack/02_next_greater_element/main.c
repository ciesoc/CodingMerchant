#include "cm_tracer.h"

int main(void) {
    int fb[] = {4, 5, 2, 10, 8, 12, 3};
    int nums[64], ans[64], st[64], resolved[64], nr = 0, sp = -1;
    int n = cm_read_input(nums, 64, fb, 7);
    for (int i = 0; i < n; ++i) ans[i] = -1;
    CM_INIT(ans, n, "Monotonic Stack: Next Greater (-1 if none)");
    for (int i = 0; i < n; ++i) {
        CM_MARK(ans, n, i, i, resolved, nr, "Process nums[i]");
        while (sp >= 0 && nums[i] > nums[st[sp]]) {
            int topIdx = st[sp--];
            CM_COMPARE(ans, n, topIdx, i, resolved, nr, "nums[i] > nums[top]");
            ans[topIdx] = nums[i];
            resolved[nr++] = topIdx;
            CM_SET(ans, n, topIdx, resolved, nr, "Resolved ans[top]");
        }
        st[++sp] = i;
    }
    CM_DONE(ans, n, resolved, nr, "Next Greater Element complete");
    return 0;
}
