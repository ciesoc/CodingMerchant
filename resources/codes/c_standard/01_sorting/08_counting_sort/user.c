void countingSort(int arr[], int n) {
    int minV = arr[0], maxV = arr[0];
    for (int i = 1; i < n; ++i) {
        if (arr[i] < minV) minV = arr[i];
        if (arr[i] > maxV) maxV = arr[i];
    }
    int cnt[512] = {0};
    for (int i = 0; i < n; ++i) cnt[arr[i] - minV]++;
    int idx = 0;
    for (int v = 0; v <= maxV - minV; ++v) {
        while (cnt[v]-- > 0) arr[idx++] = v + minV;
    }
}
