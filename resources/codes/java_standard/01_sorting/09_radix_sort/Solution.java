public class Solution {
    public static void radixSort(int[] arr) {
        if (arr.length == 0) return;
        int maxV = arr[0];
        for (int v : arr) if (v > maxV) maxV = v;
        for (int exp = 1; maxV / exp > 0; exp *= 10) {
            int[] out = new int[arr.length];
            int[] cnt = new int[10];
            for (int v : arr) cnt[(v / exp) % 10]++;
            for (int d = 1; d < 10; d++) cnt[d] += cnt[d - 1];
            for (int i = arr.length - 1; i >= 0; i--) out[--cnt[(arr[i] / exp) % 10]] = arr[i];
            System.arraycopy(out, 0, arr, 0, arr.length);
        }
    }
}
