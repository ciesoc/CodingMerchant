import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{10, 22, 35, 47, 58, 69, 81});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Two-Pointer Reverse initialized");
        int l = 0, r = n - 1;
        while (l < r) {
            CMTracer.CM_COMPARE(arr, l, r, sorted, "Select pair (" + l + ", " + r + ")");
            int t = arr[l]; arr[l] = arr[r]; arr[r] = t;
            sorted.add(l); sorted.add(r);
            CMTracer.CM_SWAP(arr, l, r, sorted, "Swap arr[" + l + "] <-> arr[" + r + "]");
            l++; r--;
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Array reversed");
    }
}
