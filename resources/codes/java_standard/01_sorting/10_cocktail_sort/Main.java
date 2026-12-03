import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{5, 1, 4, 2, 8, 0, 2});
        int left = 0, right = arr.length - 1;
        List<Integer> sorted = new ArrayList<>();
        boolean swapped = true;
        CMTracer.CM_INIT(arr, "Initialized Cocktail Sort");
        while (swapped && left < right) {
            swapped = false;
            for (int i = left; i < right; i++) {
                CMTracer.CM_COMPARE(arr, i, i + 1, sorted, "Forward compare");
                if (arr[i] > arr[i + 1]) { int t = arr[i]; arr[i] = arr[i + 1]; arr[i + 1] = t; swapped = true; CMTracer.CM_SWAP(arr, i, i + 1, sorted, "Forward swap"); }
            }
            sorted.add(right--);
            CMTracer.CM_SORTED(arr, sorted, "Right bound sorted");
            if (!swapped) break;
            swapped = false;
            for (int i = right; i > left; i--) {
                CMTracer.CM_COMPARE(arr, i - 1, i, sorted, "Backward compare");
                if (arr[i - 1] > arr[i]) { int t = arr[i - 1]; arr[i - 1] = arr[i]; arr[i] = t; swapped = true; CMTracer.CM_SWAP(arr, i - 1, i, sorted, "Backward swap"); }
            }
            sorted.add(left++);
            CMTracer.CM_SORTED(arr, sorted, "Left bound sorted");
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < arr.length; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Cocktail Sort completed");
    }
}
