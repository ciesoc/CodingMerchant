import cm_tracer as cm

raw = cm.read_input([0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1])
n = len(raw) if 6 <= len(raw) <= 24 else 16
arr = [0, 0] + [1] * (n - 2)
primes = []
cm.CM_INIT(arr, f"Sieve of Eratosthenes [0..{n-1}]")
p = 2
while p * p < n:
    if arr[p] == 1:
        cm.CM_MARK(arr, p, p, primes, f"Prime {p}: cross out multiples")
        for m in range(p * p, n, p):
            if arr[m] != 0:
                arr[m] = 0
                cm.CM_SET(arr, m, primes, f"Mark {m} composite")
    p += 1
primes = [i for i in range(2, n) if arr[i] == 1]
cm.CM_DONE(arr, primes, f"Primes < {n}: {primes}")
