public class Solution {
    public static void cocktailSort(int[] arr) {
        int left = 0, right = arr.length - 1;
        boolean swapped = true;
        while (swapped && left < right) {
            swapped = false;
            for (int i = left; i < right; i++) {
                if (arr[i] > arr[i + 1]) {
                    int t = arr[i]; arr[i] = arr[i + 1]; arr[i + 1] = t;
                    swapped = true;
                }
            }
            right--;
            if (!swapped) break;
            swapped = false;
            for (int i = right; i > left; i--) {
                if (arr[i - 1] > arr[i]) {
                    int t = arr[i - 1]; arr[i - 1] = arr[i]; arr[i] = t;
                    swapped = true;
                }
            }
            left++;
        }
    }
}
