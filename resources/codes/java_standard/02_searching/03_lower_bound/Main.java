import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{2, 5, 5, 5, 8, 12, 16, 23});
        Arrays.sort(arr);
        int n = arr.length;
        int target = n > 0 ? arr[n / 2] : 0;
        CMTracer.CM_INIT(arr, "Lower bound (first >= " + target + ")");
        int lo = 0, hi = n;
        while (lo < hi) {
            int mid = lo + (hi - lo) / 2;
            CMTracer.CM_COMPARE(arr, mid, mid, null, "Check arr[" + mid + "]=" + arr[mid]);
            if (arr[mid] >= target) {
                hi = mid;
                CMTracer.CM_MARK(arr, mid, mid, null, "high = " + hi);
            } else {
                lo = mid + 1;
                CMTracer.CM_MARK(arr, mid, mid, null, "low = " + lo);
            }
        }
        CMTracer.CM_DONE(arr, lo < n ? Collections.singletonList(lo) : null, "Lower bound index = " + lo);
    }
}
