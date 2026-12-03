import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{2, 0, 2, 1, 1, 0, 2, 1, 0});
        int n = arr.length;
        int pivotVal = 1;
        boolean only012 = true;
        for (int v : arr) if (v < 0 || v > 2) only012 = false;
        if (!only012 && n > 0) {
            int[] cp = arr.clone();
            Arrays.sort(cp);
            pivotVal = cp[n / 2];
        }
        CMTracer.CM_INIT(arr, "Dutch National Flag 3-Way Partition");
        int lo = 0, mid = 0, hi = n - 1;
        while (mid <= hi) {
            CMTracer.CM_COMPARE(arr, mid, mid, null, "Inspect arr[" + mid + "]=" + arr[mid]);
            if (arr[mid] < pivotVal) {
                if (lo != mid) {
                    int t = arr[lo]; arr[lo] = arr[mid]; arr[mid] = t;
                    CMTracer.CM_SWAP(arr, lo, mid, null, "Swap < mid");
                }
                lo++; mid++;
            } else if (arr[mid] == pivotVal) {
                CMTracer.CM_MARK(arr, mid, mid, null, "Equal to mid");
                mid++;
            } else {
                if (mid != hi) {
                    int t = arr[mid]; arr[mid] = arr[hi]; arr[hi] = t;
                    CMTracer.CM_SWAP(arr, mid, hi, null, "Swap > mid");
                }
                hi--;
            }
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "3-Way Partition complete");
    }
}
