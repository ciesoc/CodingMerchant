import java.util.*;

public class Main {
    private static void heapify(int[] arr, int size, int root, List<Integer> sorted) {
        int largest = root, l = 2 * root + 1, r = 2 * root + 2;
        if (l < size) {
            CMTracer.CM_COMPARE(arr, l, largest, sorted, "Compare left child");
            if (arr[l] > arr[largest]) largest = l;
        }
        if (r < size) {
            CMTracer.CM_COMPARE(arr, r, largest, sorted, "Compare right child");
            if (arr[r] > arr[largest]) largest = r;
        }
        if (largest != root) {
            int t = arr[root]; arr[root] = arr[largest]; arr[largest] = t;
            CMTracer.CM_SWAP(arr, root, largest, sorted, "Heapify swap");
            heapify(arr, size, largest, sorted);
        }
    }

    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{19, 7, 15, 3, 25, 11, 2});
        int n = arr.length;
        List<Integer> sorted = new ArrayList<>();
        CMTracer.CM_INIT(arr, "Initialized Heap Sort");
        for (int i = n / 2 - 1; i >= 0; i--) heapify(arr, n, i, sorted);
        for (int i = n - 1; i > 0; i--) {
            int t = arr[0]; arr[0] = arr[i]; arr[i] = t;
            CMTracer.CM_SWAP(arr, 0, i, sorted, "Extract max");
            sorted.add(i);
            CMTracer.CM_SORTED(arr, sorted, "Index finalized");
            heapify(arr, i, 0, sorted);
        }
        if (n > 0) sorted.add(0);
        CMTracer.CM_DONE(arr, sorted, "Heap Sort completed");
    }
}
