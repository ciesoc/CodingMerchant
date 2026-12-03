import java.util.ArrayList;
import java.util.List;

public class CMTracer {
    private static int stepCounter = 0;

    public static int[] readInput(int[] fallback) {
        String env = System.getenv("CM_INPUT");
        if (env == null || env.trim().isEmpty()) {
            return fallback.clone();
        }
        String[] parts = env.split(",");
        List<Integer> list = new ArrayList<>();
        for (String p : parts) {
            String s = p.trim();
            if (s.isEmpty()) continue;
            try {
                list.add(Integer.parseInt(s));
            } catch (NumberFormatException ignored) {
            }
        }
        if (list.isEmpty()) {
            return fallback.clone();
        }
        int[] out = new int[list.size()];
        for (int i = 0; i < list.size(); i++) {
            out[i] = list.get(i);
        }
        return out;
    }

    private static String escapeJson(String s) {
        if (s == null) return "";
        StringBuilder sb = new StringBuilder(s.length());
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"': sb.append("\\\""); break;
                case '\\': sb.append("\\\\"); break;
                case '\n': sb.append("\\n"); break;
                case '\r': sb.append("\\r"); break;
                case '\t': sb.append("\\t"); break;
                default: sb.append(c);
            }
        }
        return sb.toString();
    }

    private static String intArrayJson(int[] arr) {
        if (arr == null || arr.length == 0) return "[]";
        StringBuilder sb = new StringBuilder("[");
        for (int i = 0; i < arr.length; i++) {
            if (i > 0) sb.append(',');
            sb.append(arr[i]);
        }
        sb.append(']');
        return sb.toString();
    }

    private static String intListJson(List<Integer> list) {
        if (list == null || list.isEmpty()) return "[]";
        StringBuilder sb = new StringBuilder("[");
        for (int i = 0; i < list.size(); i++) {
            if (i > 0) sb.append(',');
            sb.append(list.get(i));
        }
        sb.append(']');
        return sb.toString();
    }

    public static void trace(String type, int[] arr, int[] active, List<Integer> sorted, int pivot, String message) {
        stepCounter++;
        StringBuilder sb = new StringBuilder();
        sb.append("__CM_TRACE__:{\"step\":").append(stepCounter)
          .append(",\"type\":\"").append(escapeJson(type)).append('"')
          .append(",\"array\":").append(intArrayJson(arr))
          .append(",\"active\":").append(intArrayJson(active))
          .append(",\"sorted\":").append(intListJson(sorted))
          .append(",\"pivot\":").append(pivot)
          .append(",\"message\":\"").append(escapeJson(message)).append("\"}");
        System.out.println(sb.toString());
    }

    public static void CM_INIT(int[] arr, String msg) {
        trace("init", arr, null, null, -1, msg);
    }

    public static void CM_COMPARE(int[] arr, int a, int b, List<Integer> sorted, String msg) {
        trace("compare", arr, new int[]{a, b}, sorted, -1, msg);
    }

    public static void CM_SWAP(int[] arr, int a, int b, List<Integer> sorted, String msg) {
        trace("swap", arr, new int[]{a, b}, sorted, -1, msg);
    }

    public static void CM_SET(int[] arr, int idx, List<Integer> sorted, String msg) {
        trace("set", arr, new int[]{idx}, sorted, -1, msg);
    }

    public static void CM_MARK(int[] arr, int idx, int pivot, List<Integer> sorted, String msg) {
        trace("mark", arr, idx >= 0 ? new int[]{idx} : null, sorted, pivot, msg);
    }

    public static void CM_SORTED(int[] arr, List<Integer> sorted, String msg) {
        trace("sorted", arr, null, sorted, -1, msg);
    }

    public static void CM_DONE(int[] arr, List<Integer> sorted, String msg) {
        trace("done", arr, null, sorted, -1, msg);
    }
}
