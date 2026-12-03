public class Solution {
    public static void countingSort(int[] arr) {
        if (arr.length == 0) return;
        int minV = arr[0], maxV = arr[0];
        for (int v : arr) {
            if (v < minV) minV = v;
            if (v > maxV) maxV = v;
        }
        int[] cnt = new int[maxV - minV + 1];
        for (int v : arr) cnt[v - minV]++;
        int idx = 0;
        for (int i = 0; i < cnt.length; i++) {
            while (cnt[i]-- > 0) arr[idx++] = i + minV;
        }
    }
}
