import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{-2, 1, -3, 4, -1, 2, 1, -5, 4});
        int n = arr.length;
        int cur = n > 0 ? arr[0] : 0, best = cur, start = 0, bestL = 0, bestR = 0;
        CMTracer.CM_INIT(arr, "Kadane initialized");
        for (int i = 1; i < n; i++) {
            CMTracer.CM_COMPARE(arr, i, i, null, "Extend vs restart at " + i);
            if (cur + arr[i] < arr[i]) {
                cur = arr[i]; start = i;
                CMTracer.CM_MARK(arr, i, i, null, "Restart at " + i);
            } else {
                cur += arr[i];
            }
            if (cur > best) {
                best = cur; bestL = start; bestR = i;
                List<Integer> sub = new ArrayList<>();
                for (int k = bestL; k <= bestR; k++) sub.add(k);
                CMTracer.CM_SORTED(arr, sub, "New best sum = " + best);
            }
        }
        List<Integer> opt = new ArrayList<>();
        for (int k = bestL; k <= bestR && k < n; k++) opt.add(k);
        CMTracer.CM_DONE(arr, opt, "Max subarray sum = " + best);
    }
}
