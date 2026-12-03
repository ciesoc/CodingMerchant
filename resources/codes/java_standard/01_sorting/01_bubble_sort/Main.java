import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{64, 34, 25, 12, 22, 11, 90});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized array for Bubble Sort");
        for (int i = 0; i < n - 1; i++) {
            boolean swapped = false;
            for (int j = 0; j < n - 1 - i; j++) {
                CMTracer.CM_COMPARE(arr, j, j + 1, sorted, "Compare arr[" + j + "] and arr[" + (j + 1) + "]");
                if (arr[j] > arr[j + 1]) {
                    int tmp = arr[j]; arr[j] = arr[j + 1]; arr[j + 1] = tmp;
                    swapped = true;
                    CMTracer.CM_SWAP(arr, j, j + 1, sorted, "Swap adjacent elements");
                }
            }
            sorted.add(n - 1 - i);
            CMTracer.CM_SORTED(arr, sorted, "Pass complete");
            if (!swapped) break;
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Bubble Sort completed");
    }
}
