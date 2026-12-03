import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{170, 45, 75, 90, 802, 24, 2, 66});
        int n = arr.length;
        CMTracer.CM_INIT(arr, "Initialized Radix Sort");
        int maxV = arr[0];
        for (int v : arr) if (v > maxV) maxV = v;
        for (int exp = 1; maxV / exp > 0; exp *= 10) {
            CMTracer.CM_MARK(arr, 0, -1, null, "Digit pass exp=" + exp);
            int[] out = new int[n], cnt = new int[10];
            for (int i = 0; i < n; i++) {
                CMTracer.CM_COMPARE(arr, i, i, null, "Bucket digit");
                cnt[(arr[i] / exp) % 10]++;
            }
            for (int d = 1; d < 10; d++) cnt[d] += cnt[d - 1];
            for (int i = n - 1; i >= 0; i--) out[--cnt[(arr[i] / exp) % 10]] = arr[i];
            for (int i = 0; i < n; i++) {
                arr[i] = out[i];
                CMTracer.CM_SET(arr, i, null, "Write output");
            }
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Radix Sort completed");
    }
}
