import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{1, 1, 2, 2, 2, 5, 7, 7, 9});
        Arrays.sort(arr);
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        if (n > 0) sorted.add(0);
        CMTracer.CM_INIT(arr, "Remove Duplicates initialized");
        int slow = 0;
        for (int fast = 1; fast < n; fast++) {
            CMTracer.CM_COMPARE(arr, slow, fast, sorted, "Compare slow=" + slow + " fast=" + fast);
            if (arr[fast] != arr[slow]) {
                arr[++slow] = arr[fast];
                sorted.add(slow);
                CMTracer.CM_SET(arr, slow, sorted, "Keep unique arr[" + slow + "]=" + arr[slow]);
            }
        }
        CMTracer.CM_DONE(arr, sorted, "Unique count = " + (n > 0 ? slow + 1 : 0));
    }
}
