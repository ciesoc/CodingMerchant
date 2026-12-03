import cm_tracer as cm

nums = cm.read_input([4, 5, 2, 10, 8, 12, 3])
n = len(nums)
ans = [-1] * n
stack, resolved = [], []
cm.CM_INIT(ans, "Monotonic Stack: Next Greater Element", {"nums": nums})
for i in range(n):
    cm.CM_MARK(ans, i, i, resolved, f"Process nums[{i}]={nums[i]}")
    while stack and nums[i] > nums[stack[-1]]:
        top = stack.pop()
        cm.CM_COMPARE(ans, top, i, resolved, f"nums[{i}]={nums[i]} > nums[{top}]={nums[top]}")
        ans[top] = nums[i]
        resolved.append(top)
        cm.CM_SET(ans, top, resolved, f"ans[{top}] = {nums[i]}")
    stack.append(i)
cm.CM_DONE(ans, resolved, f"Result: {ans}")
