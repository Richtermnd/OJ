target = int(input())
nums = [int(x) for x in input().split()]

for i, x in enumerate(nums):
    if x == target:
        print(i)
        break
else:
    print(-1)

