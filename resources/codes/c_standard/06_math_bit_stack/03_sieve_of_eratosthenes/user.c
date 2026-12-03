void sievePrimes(int isPrime[], int n) {
    for (int i = 2; i < n; ++i) isPrime[i] = 1;
    isPrime[0] = 0; isPrime[1] = 0;
    for (int p = 2; p * p < n; ++p) {
        if (isPrime[p]) {
            for (int m = p * p; m < n; m += p) {
                isPrime[m] = 0;
            }
        }
    }
}
