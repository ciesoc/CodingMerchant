import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] raw = CMTracer.readInput(new int[]{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1});
        int n = (raw.length >= 6 && raw.length <= 24) ? raw.length : 16;
        int[] arr = new int[n];
        for (int i = 2; i < n; i++) arr[i] = 1;
        List<Integer> primes = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Sieve of Eratosthenes");
        for (int p = 2; p * p < n; p++) {
            if (arr[p] == 1) {
                CMTracer.CM_MARK(arr, p, p, primes, "Prime " + p);
                for (int m = p * p; m < n; m += p) {
                    if (arr[m] != 0) {
                        arr[m] = 0;
                        CMTracer.CM_SET(arr, m, primes, "Mark " + m + " composite");
                    }
                }
            }
        }
        for (int i = 2; i < n; i++) if (arr[i] == 1) primes.add(i);
        CMTracer.CM_DONE(arr, primes, "Primes < " + n + " found");
    }
}
