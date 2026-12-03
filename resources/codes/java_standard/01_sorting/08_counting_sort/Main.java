import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{4, 2, 2, 8, 3, 3, 1, 6});
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized Counting Sort");
        int minV = arr[0], maxV = arr[0];
        for (int i = 0; i < arr.length; i++) {
            CMTracer.CM_COMPARE(arr, i, i, sorted, "Scan bounds");
            if (arr[i] < minV) minV = arr[i];
            if (arr[i] > maxV) maxV = arr[i];
        }
        int[] cnt = new int[maxV - minV + 1];
        for (int i = 0; i < arr.length; i++) {
            cnt[arr[i] - minV]++;
            CMTracer.CM_MARK(arr, i, i, sorted, "Count value " + arr[i]);
        }
        int idx = 0;
        for (int i = 0; i < cnt.length; i++) {
            while (cnt[i]-- > 0) {
                arr[idx] = i + minV;
                sorted.add(idx);
                CMTracer.CM_SET(arr, idx, sorted, "Write value");
                idx++;
            }
        }
        CMTracer.CM_DONE(arr, sorted, "Counting Sort completed");
    }
}
