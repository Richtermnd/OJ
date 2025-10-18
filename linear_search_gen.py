#!/usr/bin/env python3

import random
import shutil
import os

TASK_DIR = "./tests_tasks/linear_search"

def gen_test(difficulty, id):
    test_dir = TASK_DIR + "/tests" + f"/test{id}"
    shutil.rmtree(test_dir)
    os.mkdir(test_dir)
    input = open(test_dir + "/input.txt", mode="w")
    output = open(test_dir + "/output.txt", mode="w")
    num = (difficulty + 1) * 10
    nums = list(range(-num // 2, num // 2))
    random.shuffle(nums)

    target = random.choice(nums)
    if random.random() < 0.3:
        nums.remove(target)
        nums.append(target + 1)
        print(target, file=input)
        print(" ".join(map(str, nums)), file=input)
        print("-1", file=output)
    else:
        print(target, file=input)
        print(" ".join(map(str, nums)), file=input)
        print(nums.index(target), file=output)

    input.close()
    output.close()


if not os.path.exists(TASK_DIR):
    os.mkdir(TASK_DIR)

if not os.path.exists(TASK_DIR + "/tests"):
    os.mkdir(TASK_DIR + "/tests")



for i in range(5):
    gen_test(i, i)
