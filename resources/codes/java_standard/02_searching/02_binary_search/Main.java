import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{3, 9, 14, 21, 28, 35, 44, 57});
        Arrays.sort(arr);
        int n = arr.length;
        int target = n > 0 ? arr[(n * 2) / 3] : 0;
        CMTracer.CM_INIT(arr, "Sorted array; target=" + target);
        int lo = 0, hi = n - 1, found = -1;
        while (lo <= hi) {
            int mid = lo + (hi - lo) / 2;
            CMTracer.CM_COMPARE(arr, lo, mid, null, "Check mid=" + mid + " (" + arr[mid] + ")");
            if (arr[mid] == target) {
                found = mid;
                CMTracer.CM_SORTED(arr, Collections.singletonList(mid), "Found target at " + mid);
                break;
            } else if (arr[mid] < target) {
                lo = mid + 1;
                CMTracer.CM_MARK(arr, mid, mid, null, "Move low to " + lo);
            } else {
                hi = mid - 1;
                CMTracer.CM_MARK(arr, mid, mid, null, "Move high to " + hi);
            }
        }
        CMTracer.CM_DONE(arr, found >= 0 ? Collections.singletonList(found) : null, "Binary search complete");
    }
}
