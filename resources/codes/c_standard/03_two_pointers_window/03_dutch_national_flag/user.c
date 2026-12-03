void sortColors(int arr[], int n) {
    int lo = 0, mid = 0, hi = n - 1;
    while (mid <= hi) {
        if (arr[mid] == 0) {
            int t = arr[lo]; arr[lo] = arr[mid]; arr[mid] = t;
            ++lo; ++mid;
        } else if (arr[mid] == 1) {
            ++mid;
        } else {
            int t = arr[mid]; arr[mid] = arr[hi]; arr[hi] = t;
            --hi;
        }
    }
}
