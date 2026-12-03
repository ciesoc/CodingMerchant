def sieve_primes(n):
    is_prime = [0, 0] + [1] * (n - 2)
    p = 2
    while p * p < n:
        if is_prime[p]:
            for m in range(p * p, n, p):
                is_prime[m] = 0
        p += 1
    return is_prime
