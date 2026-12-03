import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{35, 33, 42, 10, 14, 19, 27, 44});
        int n = arr.length;
        List<Integer> empty = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized Shell Sort");
        for (int gap = n / 2; gap > 0; gap /= 2) {
            CMTracer.CM_MARK(arr, gap, gap, empty, "Pass gap=" + gap);
            for (int i = gap; i < n; i++) {
                int temp = arr[i], j = i;
                while (j >= gap) {
                    CMTracer.CM_COMPARE(arr, j - gap, j, empty, "Compare gap elements");
                    if (arr[j - gap] > temp) {
                        arr[j] = arr[j - gap];
                        CMTracer.CM_SET(arr, j, empty, "Shift by gap");
                        j -= gap;
                    } else break;
                }
                arr[j] = temp;
                CMTracer.CM_SET(arr, j, empty, "Place element");
            }
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Shell Sort completed");
    }
}
