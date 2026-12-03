import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{18, 42, 7, 25, 63, 14, 9});
        int n = arr.length;
        int target = n > 2 ? arr[n - 2] : (n > 0 ? arr[0] : 0);
        CMTracer.CM_INIT(arr, "Linear search for target=" + target);
        int found = -1;
        for (int i = 0; i < n; i++) {
            CMTracer.CM_COMPARE(arr, i, i, null, "Check arr[" + i + "]=" + arr[i]);
            if (arr[i] == target) {
                found = i;
                CMTracer.CM_SORTED(arr, Collections.singletonList(i), "Found target at " + i);
                break;
            }
        }
        CMTracer.CM_DONE(arr, found >= 0 ? Collections.singletonList(found) : null, "Linear search complete");
    }
}
