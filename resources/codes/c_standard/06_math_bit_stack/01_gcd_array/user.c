int gcdVal(int a, int b) {
    while (b != 0) {
        int t = a % b; a = b; b = t;
    }
    return a;
}

int gcdArray(int arr[], int n) {
    int cur = arr[0];
    for (int i = 1; i < n; ++i) {
        cur = gcdVal(cur, arr[i]);
        arr[i] = cur;
    }
    return cur;
}
