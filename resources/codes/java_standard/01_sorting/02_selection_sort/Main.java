import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{29, 10, 14, 37, 13, 55, 8});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized Selection Sort");
        for (int i = 0; i < n - 1; i++) {
            int minIdx = i;
            for (int j = i + 1; j < n; j++) {
                CMTracer.CM_COMPARE(arr, minIdx, j, sorted, "Compare candidate with arr[" + j + "]");
                if (arr[j] < arr[minIdx]) {
                    minIdx = j;
                    CMTracer.CM_MARK(arr, minIdx, minIdx, sorted, "Updated minIdx=" + minIdx);
                }
            }
            if (minIdx != i) {
                int tmp = arr[i]; arr[i] = arr[minIdx]; arr[minIdx] = tmp;
                CMTracer.CM_SWAP(arr, i, minIdx, sorted, "Swap minimum");
            }
            sorted.add(i);
            CMTracer.CM_SORTED(arr, sorted, "Position sorted");
        }
        if (n > 0) sorted.add(n - 1);
        CMTracer.CM_DONE(arr, sorted, "Selection Sort completed");
    }
}
