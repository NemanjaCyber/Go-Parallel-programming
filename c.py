# Regenerating the file due to environment reset

import random

# Define the range and count of integers
count = 1572864
range_values = [-1, 1, 2]

# Generate the integers
numbers = (random.choice(range_values) for _ in range(count))

# Write the numbers to a file
file_path = "./numbers.txt"
with open(file_path, "w") as file:
    file.write(" ".join(map(str, numbers)))

file_path
