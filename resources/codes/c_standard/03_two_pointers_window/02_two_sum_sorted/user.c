void twoSumSorted(const int arr[], int n, int target, int out[2]) {
    int l = 0, r = n - 1;
    out[0] = -1; out[1] = -1;
    while (l < r) {
        int sum = arr[l] + arr[r];
        if (sum == target) {
            out[0] = l; out[1] = r;
            return;
        } else if (sum < target) {
            ++l;
        } else {
            --r;
        }
    }
}
