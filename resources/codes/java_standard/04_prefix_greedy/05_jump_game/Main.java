import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{2, 3, 1, 1, 4, 2, 1});
        int n = arr.length;
        CMTracer.CM_INIT(arr, "Jump Game Greedy Reachability");
        int farthest = 0;
        List<Integer> reached = new ArrayList<>();
        boolean ok = true;
        for (int i = 0; i < n; i++) {
            CMTracer.CM_COMPARE(arr, i, i, reached, "i=" + i + " farthest=" + farthest);
            if (i > farthest) {
                ok = false;
                CMTracer.CM_MARK(arr, i, farthest, reached, "Stuck at " + i);
                break;
            }
            reached.add(i);
            if (i + arr[i] > farthest) {
                farthest = Math.min(n - 1, i + arr[i]);
                CMTracer.CM_MARK(arr, farthest, farthest, reached, "Extend farthest to " + farthest);
            }
        }
        if (ok) {
            reached.clear();
            for (int i = 0; i < n; i++) reached.add(i);
        }
        CMTracer.CM_DONE(arr, reached, "Reachable = " + ok);
    }
}
