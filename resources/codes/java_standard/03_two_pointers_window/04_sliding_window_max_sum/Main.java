import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{4, 2, 1, 7, 8, 1, 2, 8, 1, 0});
        int n = arr.length;
        int k = Math.min(3, n);
        CMTracer.CM_INIT(arr, "Sliding Window Max Sum (k=" + k + ")");
        int winSum = 0, bestStart = 0;
        for (int i = 0; i < k; i++) {
            winSum += arr[i];
            CMTracer.CM_MARK(arr, i, i, null, "Accumulate arr[" + i + "]");
        }
        int best = winSum;
        for (int i = k; i < n; i++) {
            winSum += arr[i] - arr[i - k];
            CMTracer.CM_COMPARE(arr, i - k + 1, i, null, "Window sum=" + winSum);
            if (winSum > best) {
                best = winSum;
                bestStart = i - k + 1;
                CMTracer.CM_MARK(arr, bestStart, bestStart, null, "New max=" + best);
            }
        }
        List<Integer> bestRange = new ArrayList<>();
        for (int w = bestStart; w < bestStart + k && w < n; w++) bestRange.add(w);
        CMTracer.CM_DONE(arr, bestRange, "Max window sum = " + best);
    }
}
