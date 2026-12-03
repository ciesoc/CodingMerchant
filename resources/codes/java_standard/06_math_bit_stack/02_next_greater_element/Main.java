import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] nums = CMTracer.readInput(new int[]{4, 5, 2, 10, 8, 12, 3});
        int n = nums.length;
        int[] ans = new int[n];
        Arrays.fill(ans, -1);
        Deque<Integer> st = new ArrayDeque<>();
        List<Integer> resolved = new ArrayList<>();
        CMTracer.CM_INIT(ans, "Monotonic Stack: Next Greater Element");
        for (int i = 0; i < n; i++) {
            CMTracer.CM_MARK(ans, i, i, resolved, "Process nums[" + i + "]=" + nums[i]);
            while (!st.isEmpty() && nums[i] > nums[st.peek()]) {
                int top = st.pop();
                CMTracer.CM_COMPARE(ans, top, i, resolved, "nums[" + i + "] > nums[" + top + "]");
                ans[top] = nums[i];
                resolved.add(top);
                CMTracer.CM_SET(ans, top, resolved, "ans[" + top + "] = " + nums[i]);
            }
            st.push(i);
        }
        CMTracer.CM_DONE(ans, resolved, "Next Greater Element complete");
    }
}
