import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] orig = CMTracer.readInput(new int[]{10, 12, 15, 11, 18, 20, 14});
        int n = orig.length;
        int[] arr = orig.clone();
        int[] diff = new int[n];
        CMTracer.CM_INIT(arr, "Difference array (+10 on [1..n-2])");
        if (n > 0) diff[0] = orig[0];
        for (int i = 1; i < n; i++) {
            diff[i] = orig[i] - orig[i - 1];
            arr[i] = diff[i];
            CMTracer.CM_SET(arr, i, null, "diff[" + i + "]=" + diff[i]);
        }
        int l = 1, r = n - 2, delta = 10;
        if (l <= r && l >= 0 && r < n) {
            diff[l] += delta; arr[l] = diff[l];
            CMTracer.CM_MARK(arr, l, l, null, "diff[" + l + "] += " + delta);
            if (r + 1 < n) {
                diff[r + 1] -= delta; arr[r + 1] = diff[r + 1];
                CMTracer.CM_MARK(arr, r + 1, r + 1, null, "diff[" + (r + 1) + "] -= " + delta);
            }
        }
        List<Integer> sorted = new ArrayList<>();
        if (n > 0) { arr[0] = diff[0]; sorted.add(0); }
        for (int i = 1; i < n; i++) {
            arr[i] = arr[i - 1] + diff[i];
            sorted.add(i);
            CMTracer.CM_SET(arr, i, sorted, "Restored arr[" + i + "]=" + arr[i]);
        }
        CMTracer.CM_DONE(arr, sorted, "Difference array update complete");
    }
}
