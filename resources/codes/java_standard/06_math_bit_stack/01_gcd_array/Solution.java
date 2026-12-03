public class Solution {
    public static int gcdVal(int a, int b) {
        while (b != 0) {
            int t = a % b; a = b; b = t;
        }
        return a;
    }

    public static int gcdArray(int[] arr) {
        int cur = arr[0];
        for (int i = 1; i < arr.length; i++) {
            cur = gcdVal(cur, arr[i]);
            arr[i] = cur;
        }
        return cur;
    }
}
