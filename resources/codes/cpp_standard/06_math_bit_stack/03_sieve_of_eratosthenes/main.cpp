#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> raw = cm::read_input({0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1});
    int n = (raw.size() >= 6 && raw.size() <= 24) ? static_cast<int>(raw.size()) : 16;
    std::vector<int> arr(n, 1);
    arr[0] = 0; arr[1] = 0;
    std::vector<int> primes;
    CM_INIT(arr, "Sieve of Eratosthenes (1=prime, 0=composite)");
    for (int p = 2; p * p < n; ++p) {
        if (arr[p] == 1) {
            CM_MARK(arr, p, p, primes, "Prime found, cross multiples");
            for (int m = p * p; m < n; m += p) {
                if (arr[m] != 0) {
                    arr[m] = 0;
                    CM_SET(arr, m, primes, "Mark composite");
                }
            }
        }
    }
    for (int i = 2; i < n; ++i) if (arr[i] == 1) primes.push_back(i);
    CM_DONE(arr, primes, "Prime sieve complete");
    return 0;
}
