import cm_tracer as cm

arr = cm.read_input([19, 7, 15, 3, 25, 11, 2])
n = len(arr)
sorted_idx = []
cm.CM_INIT(arr, "Initialized Heap Sort")

def heapify(size, root):
    largest = root
    l, r = 2 * root + 1, 2 * root + 2
    if l < size:
        cm.CM_COMPARE(arr, l, largest, sorted_idx, f"Compare left arr[{l}] vs arr[{largest}]")
        if arr[l] > arr[largest]: largest = l
    if r < size:
        cm.CM_COMPARE(arr, r, largest, sorted_idx, f"Compare right arr[{r}] vs arr[{largest}]")
        if arr[r] > arr[largest]: largest = r
    if largest != root:
        arr[root], arr[largest] = arr[largest], arr[root]
        cm.CM_SWAP(arr, root, largest, sorted_idx, f"Heapify swap {root} <-> {largest}")
        heapify(size, largest)

for i in range(n // 2 - 1, -1, -1):
    heapify(n, i)
for i in range(n - 1, 0, -1):
    arr[0], arr[i] = arr[i], arr[0]
    cm.CM_SWAP(arr, 0, i, sorted_idx, f"Extract max to {i}")
    sorted_idx.append(i)
    cm.CM_SORTED(arr, sorted_idx, f"Index {i} finalized")
    heapify(i, 0)
cm.CM_DONE(arr, list(range(n)), "Heap Sort completed")
