#include "cm_tracer.h"

int main(void) {
    int fb[16] = {0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1};
    int raw[64], arr[64], primes[64], np = 0;
    int rlen = cm_read_input(raw, 64, fb, 16);
    int n = (rlen >= 6 && rlen <= 24) ? rlen : 16;
    arr[0] = 0; arr[1] = 0;
    for (int i = 2; i < n; ++i) arr[i] = 1;
    CM_INIT(arr, n, "Sieve of Eratosthenes (1=prime, 0=composite)");
    for (int p = 2; p * p < n; ++p) {
        if (arr[p] == 1) {
            CM_MARK(arr, n, p, p, primes, np, "Prime found");
            for (int m = p * p; m < n; m += p) {
                if (arr[m] != 0) {
                    arr[m] = 0;
                    CM_SET(arr, n, m, primes, np, "Cross out composite");
                }
            }
        }
    }
    for (int i = 2; i < n; ++i) if (arr[i] == 1) primes[np++] = i;
    CM_DONE(arr, n, primes, np, "Prime sieve complete");
    return 0;
}
