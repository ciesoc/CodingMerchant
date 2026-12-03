import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{3, 6, 2, 8, 5, 1, 7});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        if (n > 0) sorted.add(0);
        CMTracer.CM_INIT(arr, "Build In-Place Prefix Sum");
        for (int i = 1; i < n; i++) {
            CMTracer.CM_COMPARE(arr, i - 1, i, sorted, "Add arr[" + (i - 1) + "] + arr[" + i + "]");
            arr[i] += arr[i - 1];
            sorted.add(i);
            CMTracer.CM_SET(arr, i, sorted, "pref[" + i + "] = " + arr[i]);
        }
        CMTracer.CM_DONE(arr, sorted, "Prefix sum complete");
    }
}
