import java.util.*;

public class Main {
    private static void msort(int[] arr, int l, int r) {
        if (l >= r) return;
        int mid = l + (r - l) / 2;
        CMTracer.CM_MARK(arr, mid, mid, null, "Split subarray");
        msort(arr, l, mid);
        msort(arr, mid + 1, r);
        int[] left = Arrays.copyOfRange(arr, l, mid + 1);
        int[] right = Arrays.copyOfRange(arr, mid + 1, r + 1);
        int i = 0, j = 0, k = l;
        while (i < left.length && j < right.length) {
            CMTracer.CM_COMPARE(arr, l + i, mid + 1 + j, null, "Compare halves");
            arr[k] = (left[i] <= right[j]) ? left[i++] : right[j++];
            CMTracer.CM_SET(arr, k, null, "Set merged value");
            k++;
        }
        while (i < left.length) { arr[k] = left[i++]; CMTracer.CM_SET(arr, k++, null, "Copy left"); }
        while (j < right.length) { arr[k] = right[j++]; CMTracer.CM_SET(arr, k++, null, "Copy right"); }
        CMTracer.CM_SORTED(arr, null, "Merged range");
    }

    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{38, 27, 43, 3, 9, 82, 10});
        CMTracer.CM_INIT(arr, "Initialized Merge Sort");
        msort(arr, 0, arr.length - 1);
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < arr.length; i++) all.add(i);
        CMTracer.CM_DONE(arr, all, "Merge Sort completed");
    }
}
