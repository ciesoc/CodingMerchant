def gcd_val(a, b):
    while b:
        a, b = b, a % b
    return a

def gcd_array(arr):
    cur = arr[0]
    for i in range(1, len(arr)):
        cur = gcd_val(cur, arr[i])
        arr[i] = cur
    return cur
