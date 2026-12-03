def next_greater_elements(nums):
    ans = [-1] * len(nums)
    stack = []
    for i, x in enumerate(nums):
        while stack and x > nums[stack[-1]]:
            ans[stack.pop()] = x
        stack.append(i)
    return ans
