void reverseArray(int arr[], int n) {
    int l = 0, r = n - 1;
    while (l < r) {
        int t = arr[l]; arr[l] = arr[r]; arr[r] = t;
        ++l;
        --r;
    }
}
