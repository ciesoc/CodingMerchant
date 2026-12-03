public class Solution {
    public static int[] sievePrimes(int n) {
        int[] isPrime = new int[n];
        for (int i = 2; i < n; i++) isPrime[i] = 1;
        for (int p = 2; p * p < n; p++) {
            if (isPrime[p] == 1) {
                for (int m = p * p; m < n; m += p) {
                    isPrime[m] = 0;
                }
            }
        }
        return isPrime;
    }
}
