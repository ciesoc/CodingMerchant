import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{12, 11, 13, 5, 6, 20, 3});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        sorted.add(0);
        CMTracer.CM_INIT(arr, "Initialized Insertion Sort");
        for (int i = 1; i < n; i++) {
            int key = arr[i], j = i - 1;
            CMTracer.CM_MARK(arr, i, i, sorted, "Pick key=" + key);
            while (j >= 0 && arr[j] > key) {
                CMTracer.CM_COMPARE(arr, j, j + 1, sorted, "Shift comparison");
                arr[j + 1] = arr[j];
                CMTracer.CM_SET(arr, j + 1, sorted, "Shift element right");
                j--;
            }
            arr[j + 1] = key;
            sorted.add(i);
            CMTracer.CM_SET(arr, j + 1, sorted, "Insert key=" + key);
        }
        CMTracer.CM_DONE(arr, sorted, "Insertion Sort completed");
    }
}
