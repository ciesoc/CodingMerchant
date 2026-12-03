import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{2, 7, 11, 15, 19, 24, 30});
        Arrays.sort(arr);
        int n = arr.length;
        int target = n >= 4 ? (arr[1] + arr[n - 2]) : (n >= 2 ? arr[0] + arr[n - 1] : 0);
        CMTracer.CM_INIT(arr, "Two Sum Sorted (target=" + target + ")");
        int l = 0, r = n - 1;
        List<Integer> ans = new ArrayList<>();
        while (l < r) {
            int sum = arr[l] + arr[r];
            CMTracer.CM_COMPARE(arr, l, r, null, "sum=" + sum + " vs " + target);
            if (sum == target) {
                ans.add(l); ans.add(r);
                CMTracer.CM_SORTED(arr, ans, "Matched pair (" + l + ", " + r + ")");
                break;
            } else if (sum < target) {
                l++;
                CMTracer.CM_MARK(arr, l, l, null, "Advance left to " + l);
            } else {
                r--;
                CMTracer.CM_MARK(arr, r, r, null, "Shrink right to " + r);
            }
        }
        CMTracer.CM_DONE(arr, ans, "Two Sum complete");
    }
}
