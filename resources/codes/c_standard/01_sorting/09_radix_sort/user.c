void radixSort(int arr[], int n) {
    int maxV = arr[0];
    for (int i = 1; i < n; ++i) if (arr[i] > maxV) maxV = arr[i];
    for (int exp = 1; maxV / exp > 0; exp *= 10) {
        int out[64], cnt[10] = {0};
        for (int i = 0; i < n; ++i) cnt[(arr[i] / exp) % 10]++;
        for (int d = 1; d < 10; ++d) cnt[d] += cnt[d - 1];
        for (int i = n - 1; i >= 0; --i) out[--cnt[(arr[i] / exp) % 10]] = arr[i];
        for (int i = 0; i < n; ++i) arr[i] = out[i];
    }
}
