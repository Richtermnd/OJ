target = int(input())
nums = [int(x) for x in input().split()]

l, r = 0, len(nums) - 1

while l <= r:
    pivot = (r + l) // 2
    if nums[pivot] == target:
        print(pivot)
        break
    elif nums[pivot] > target:
        r = pivot - 1
    elif nums[pivot] < target:
        l = pivot + 1
else:
    print(-1)
