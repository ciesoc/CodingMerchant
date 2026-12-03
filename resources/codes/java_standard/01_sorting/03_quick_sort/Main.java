import java.util.*;

public class Main {
    private static void qsort(int[] arr, int lo, int hi, List<Integer> sorted) {
        if (lo >= hi) {
            if (lo == hi && lo >= 0) sorted.add(lo);
            return;
        }
        int pivot = arr[hi], i = lo;
        CMTracer.CM_MARK(arr, hi, hi, sorted, "Choose pivot " + pivot);
        for (int j = lo; j < hi; j++) {
            CMTracer.CM_COMPARE(arr, j, hi, sorted, "Compare with pivot");
            if (arr[j] < pivot) {
                if (i != j) {
                    int t = arr[i]; arr[i] = arr[j]; arr[j] = t;
                    CMTracer.CM_SWAP(arr, i, j, sorted, "Swap smaller element");
                }
                i++;
            }
        }
        if (i != hi) {
            int t = arr[i]; arr[i] = arr[hi]; arr[hi] = t;
            CMTracer.CM_SWAP(arr, i, hi, sorted, "Place pivot");
        }
        sorted.add(i);
        CMTracer.CM_SORTED(arr, sorted, "Pivot placed");
        qsort(arr, lo, i - 1, sorted);
        qsort(arr, i + 1, hi, sorted);
    }

    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{38, 27, 43, 3, 9, 82, 10});
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized Quick Sort");
        qsort(arr, 0, arr.length - 1, sorted);
        CMTracer.CM_DONE(arr, sorted, "Quick Sort completed");
    }
}
