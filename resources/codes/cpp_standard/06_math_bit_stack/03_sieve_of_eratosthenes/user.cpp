#include <vector>

std::vector<int> sievePrimes(int n) {
    std::vector<int> isPrime(n, 1);
    if (n > 0) isPrime[0] = 0;
    if (n > 1) isPrime[1] = 0;
    for (int p = 2; p * p < n; ++p) {
        if (isPrime[p]) {
            for (int m = p * p; m < n; m += p) {
                isPrime[m] = 0;
            }
        }
    }
    return isPrime;
}
