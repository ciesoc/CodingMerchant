import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{5, 14, 29, 48, 37, 21, 16, 8});
        int n = arr.length;
        CMTracer.CM_INIT(arr, "Find Peak Element");
        int lo = 0, hi = n - 1;
        while (lo < hi) {
            int mid = lo + (hi - lo) / 2;
            CMTracer.CM_COMPARE(arr, mid, mid + 1, null, "Compare slope");
            if (arr[mid] < arr[mid + 1]) {
                lo = mid + 1;
                CMTracer.CM_MARK(arr, lo, lo, null, "Rising -> low=" + lo);
            } else {
                hi = mid;
                CMTracer.CM_MARK(arr, hi, hi, null, "Falling -> high=" + hi);
            }
        }
        CMTracer.CM_DONE(arr, n > 0 ? Collections.singletonList(lo) : null, "Peak found at " + lo);
    }
}
