int maxSubArray(const int arr[], int n) {
    int cur = arr[0], best = arr[0];
    for (int i = 1; i < n; ++i) {
        if (cur + arr[i] < arr[i]) {
            cur = arr[i];
        } else {
            cur += arr[i];
        }
        if (cur > best) best = cur;
    }
    return best;
}
