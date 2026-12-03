int maxWindowSum(const int arr[], int n, int k) {
    int winSum = 0;
    for (int i = 0; i < k && i < n; ++i) {
        winSum += arr[i];
    }
    int best = winSum;
    for (int i = k; i < n; ++i) {
        winSum += arr[i] - arr[i - k];
        if (winSum > best) best = winSum;
    }
    return best;
}
