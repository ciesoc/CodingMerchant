void buildPrefixSum(int arr[], int n) {
    for (int i = 1; i < n; ++i) {
        int prev = arr[i - 1], cur = arr[i];
        arr[i] = prev + cur;
    }
}
