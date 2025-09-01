import numpy as np
import matplotlib.pyplot as plt

# Updated data for Go, Java, and C#
go_times = {
    "No Multithreading": [22051957000, 19166289400, 20273619800, 21281045500, 20583354700, 19151520600, 19026475600],
    "Threading with 1 thread": [20154870400, 20622088800, 19899719200, 18861517200, 20438769200, 19613377900, 19407861100],
    "Multithreading with 2 threads": [9911406700, 9679413200, 10164703300, 9879100600, 8907991200, 9504459600, 9599093700],
    "Multithreading with 4 threads": [5399777500, 5319835700, 5510888700, 6236841800, 6386469200, 6492423600, 6612461000],
    "Multithreading with 8 threads": [6629596700, 7146159300, 6954014200, 7480919500, 6852189600, 7677158300, 7366480100],
    "Multithreading with 16 threads": [6948170800, 7293672800, 7126564800, 8166522500, 6914193800, 6869613800, 6713438300],
}

java_times = {
    "No Multithreading": [26125445100, 26208306900, 26298394100, 26192653400, 26005313200, 26095051900, 26077695900],
    "Threading with 1 thread": [27392125100, 26174978200, 26312941400, 26119859800, 26122513800, 26365251000, 26447282300],
    "Multithreading with 2 threads": [13619079300, 13535376900, 14008375600, 13476990100, 13129426800, 13482427900, 13581666500],
    "Multithreading with 4 threads": [8086756400, 8189142100, 8121267300, 8450584900, 8359701300, 7647711400, 7851350000],
    "Multithreading with 8 threads": [6788333400, 7028148800, 6984784700, 6658652500, 6775748600, 6669552900, 6770573300],
    "Multithreading with 16 threads": [6145683800, 6529150800, 6914884600, 6731497700, 7592427900, 6450838900, 6560001100],
}

csharp_times = {
    "No Multithreading": [34731928000, 34541710300, 34268709300, 33943857500, 33498181100, 33605861900, 37592812400],
    "Threading with 1 thread": [35925215500, 33790866900, 36101432000, 34429288400, 37418163800, 33211341000, 34546516000],
    "Multithreading with 2 threads": [19564901300, 18091326500, 18122511300, 18425214200, 18670273100, 18790804100, 19079081700],
    "Multithreading with 4 threads": [9842264000, 9424268200, 9608083300, 9100648900, 9798649400, 9794743500, 9552399300],
    "Multithreading with 8 threads": [7718854300, 7731922200, 7798082400, 7761441700, 7920327300, 7641700800, 7727023200],
    "Multithreading with 16 threads": [7862009600, 7880907900, 7761304400, 7806116800, 7788688900, 7855186100, 7708531500],
}

def calculate_average(times):
    """Calculate the average after removing the highest and lowest values."""
    times_sorted = sorted(times)
    # Remove the highest and lowest values
    return np.average(times_sorted[1:-1])

# Calculate medians in nanoseconds
go_average_ns = [calculate_average(times) for times in go_times.values()]
java_average_ns = [calculate_average(times) for times in java_times.values()]
csharp_average_ns = [calculate_average(times) for times in csharp_times.values()]

# Convert nanoseconds to seconds
def convert_to_seconds(ns_values):
    return [value / 1e9 for value in ns_values]

# Convert medians to seconds
go_average_sec = convert_to_seconds(go_average_ns)
java_average_sec = convert_to_seconds(java_average_ns)
csharp_average_sec = convert_to_seconds(csharp_average_ns)

# Plot the data
labels = ['No Multithreading', '1 Thread', '2 Threads', '4 Threads', '8 Threads', '16 Threads']

plt.figure(figsize=(10, 6))
plt.plot(labels, go_average_sec, label='Go', marker='o')
plt.plot(labels, java_average_sec, label='Java', marker='s')
plt.plot(labels, csharp_average_sec, label='C#', marker='^')

plt.title('Execution Time Comparison (Average) by Threads and Language')
plt.xlabel('Threading Configuration')
plt.ylabel('Execution Time (seconds)')
plt.legend()
plt.grid(True)
plt.xticks(rotation=45)
plt.tight_layout()

plt.show()