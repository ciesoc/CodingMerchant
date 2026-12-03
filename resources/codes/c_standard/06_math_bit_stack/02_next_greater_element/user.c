void nextGreaterElements(const int nums[], int n, int ans[]) {
    int st[64], top = -1;
    for (int i = 0; i < n; ++i) ans[i] = -1;
    for (int i = 0; i < n; ++i) {
        while (top >= 0 && nums[i] > nums[st[top]]) {
            ans[st[top--]] = nums[i];
        }
        st[++top] = i;
    }
}
