using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Runtime;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;

class Program
{
    static int[] ReadFile(string filePath)
    {
        return File.ReadAllText(filePath)
            .Split(new[] { ' ' }, StringSplitOptions.RemoveEmptyEntries)
            .Select(int.Parse)
            .ToArray();
    }

    public static async Task SortInParallel(int n, int nrOfThreads, int[] arr)
    {
        for (int phase = 0; phase < n; phase++)
        {
            int currentPhase = phase;
            var tasks = new List<Task>();

            for (int t = 0; t < nrOfThreads; t++)
            {
                int threadId = t;
                tasks.Add(Task.Run(() =>
                {
                    int startIdx = threadId * (n / nrOfThreads);
                    int endIdx = (threadId == nrOfThreads - 1) ? n - 1 : startIdx + (n / nrOfThreads);

                    for (int i = startIdx + (currentPhase % 2); i < endIdx; i += 2)
                    {
                        if (i + 1 < n && arr[i] > arr[i + 1])
                        {
                            int temp = arr[i];
                            arr[i] = arr[i + 1];
                            arr[i + 1] = temp;
                        }
                    }
                }));
            }

            await Task.WhenAll(tasks);
        }
    }

    public static async Task Main(string[] args)
    {
        if (args.Length != 2)
        {
            Console.WriteLine("Usage: dotnet run <input_file> <num_threads>");
            return;
        }

        string filePath = args[0];
        int nrOfThreads = int.Parse(args[1]);

        int[] arr = ReadFile(filePath);

        int n = arr.Length;


        if (nrOfThreads == 0)
        {
            var watch = System.Diagnostics.Stopwatch.StartNew();

            for (int phase = 0; phase < n; phase++)
            {
                for (int i = phase % 2; i < n - 1; i += 2)
                {
                    if (arr[i] > arr[i + 1])
                    {
                        int temp = arr[i];
                        arr[i] = arr[i + 1];
                        arr[i + 1] = temp;
                    }
                }
            }

            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine("Vreme izvrsenja: " + elapsedNs + " ns");
        }
        else
        {
            var watch = System.Diagnostics.Stopwatch.StartNew();

            await SortInParallel(n, nrOfThreads, arr);

            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine("Vreme izvrsenja: " + elapsedNs + " ns");
        }
    }
}