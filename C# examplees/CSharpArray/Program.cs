using System;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Numerics;
using System.Runtime;
using System.Threading;

class Program
{
    static BigInteger result = 1;
    static readonly Mutex mutex = new Mutex();

    static int[] ReadFile(string filePath)
    {
        try
        {
            return File.ReadAllLines(filePath)
                       .SelectMany(line => line.Split(' ', StringSplitOptions.RemoveEmptyEntries))
                       .Select(int.Parse)
                       .ToArray();
        }
        catch (Exception ex)
        {
            Console.WriteLine($"Error reading file: {ex.Message}");
            return Array.Empty<int>();
        }
    }

    static void Product(int[] array)
    {
        foreach (var num in array)
        {
            result *= num;
        }
    }

    static void PartialProduct(int[] segment)
    {
        BigInteger partialResult = 1;
        foreach (var num in segment)
        {
            partialResult *= num;
        }

        mutex.WaitOne();
        try
        {
            result *= partialResult;
        }
        finally
        {
            mutex.ReleaseMutex();
        }
    }

    static List<int[]> SplitArray(int[] array, int nrOfThreads)
    {
        List<int[]> segments = new List<int[]>();
        int arrayLen = array.Length;
        int splitSize = arrayLen / nrOfThreads;

        for (int i = 0; i < nrOfThreads; i++)
        {
            int startIdx = i * splitSize;
            int endIdx = startIdx + splitSize;

            segments.Add(array[startIdx..endIdx]);
        }

        return segments;
    }

    static void Main(string[] args)
    {
        if (args.Length < 2)
        {
            Console.WriteLine("Invalid arguments");
            return;
        }

        string filePath = args[0];
        int nrOfThreads = int.Parse(args[1]);

        int[] array = ReadFile(filePath);

        var threads = new List<Thread>();
        int arrayLen = array.Length;

        if (nrOfThreads == 0)
        {
            var watch = System.Diagnostics.Stopwatch.StartNew();

            Product(array);

            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine($"Vreme izvrsenja: {elapsedNs} ns");
        }
        else
        {
            List<int[]> segments = SplitArray(array, nrOfThreads);
            var watch = System.Diagnostics.Stopwatch.StartNew();

            for (int i = 0; i < nrOfThreads; i++)
            {
                int[] segment = segments[i];
                var thread = new Thread(() => PartialProduct(segment));
                threads.Add(thread);
                thread.Start();
            }

            foreach (var thread in threads)
            {
                thread.Join();
            }

            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine($"Vreme izvrsenja: {elapsedNs} ns");
        }
    }
}