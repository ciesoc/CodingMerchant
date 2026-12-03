import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{48, 36, 60, 24, 84, 18});
        int n = arr.length;
        CMTracer.CM_INIT(arr, "Euclidean GCD Reduction");
        int cur = n > 0 ? Math.abs(arr[0]) : 0;
        List<Integer> sorted = new ArrayList<>();
        if (n > 0) sorted.add(0);
        for (int i = 1; i < n; i++) {
            int a = cur, b = Math.abs(arr[i]);
            CMTracer.CM_COMPARE(arr, i - 1, i, sorted, "gcd(" + a + ", " + b + ")");
            while (b != 0) { int t = a % b; a = b; b = t; }
            cur = a;
            arr[i] = cur;
            sorted.add(i);
            CMTracer.CM_SET(arr, i, sorted, "Prefix GCD = " + cur);
        }
        CMTracer.CM_DONE(arr, sorted, "Array GCD = " + cur);
    }
}
