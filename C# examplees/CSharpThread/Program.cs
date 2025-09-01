using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Runtime;
using System.Threading;
using System.Diagnostics;
class CSharpThread
{
    public List<List<List<int>>> Read(string filename)
    {
        var A = new List<List<int>>();
        var B = new List<List<int>>();
        string line;

        using (var sr = new StreamReader(filename))
        {
            while ((line = sr.ReadLine()) != null)
            {
                if (string.IsNullOrWhiteSpace(line))
                {
                    break;
                }
                var numbers = line.Split(' ', StringSplitOptions.RemoveEmptyEntries)
                                  .Select(int.Parse)
                                  .ToList();
                A.Add(numbers);
            }

            while ((line = sr.ReadLine()) != null)
            {
                var numbers = line.Split(' ', StringSplitOptions.RemoveEmptyEntries)
                                  .Select(int.Parse)
                                  .ToList();
                B.Add(numbers);
            }
        }

        return new List<List<List<int>>> { A, B };
    }

    public int[,] MatrixMultiplication(List<List<int>> A, List<List<int>> B, int m, int n)
    {
        var C = new int[m, n];

        for (int i = 0; i < m; i++)
        {
            for (int k = 0; k < n; k++)
            {
                int temp = A[i][k];
                for (int j = 0; j < n; j++)
                {
                    C[i, j] += temp * B[k][j];
                }
            }
        }

        return C;
    }

    public List<List<List<int>>> SplitMatrix(List<List<int>> A, int nrOfThreads)
    {
        int n = A.Count;
        int m = n / nrOfThreads;
        var B = new List<List<List<int>>>();

        for (int i = 0; i < nrOfThreads; i++)
        {
            B.Add(A.Skip(i * m).Take(m).ToList());
        }

        return B;
    }

    public void Start(string filename, int nrOfThreads)
    {
        var matrices = Read(filename);
        var A = matrices[0];
        var B = matrices[1];

        if (nrOfThreads <= 0)
        {
            int n = A.Count;
            var watch = System.Diagnostics.Stopwatch.StartNew();
            var C = MatrixMultiplication(A, B, n, n);
            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine("Vreme izvrsenja: " + elapsedNs + " ns");
        }
        else
        {
            if (A.Count % nrOfThreads != 0)
            {
                Console.WriteLine("Invalid number of threads");
                Environment.Exit(1);
            }

            var threads = new List<Thread>();
            var result = new int[nrOfThreads][,];
            var workerMatrices = SplitMatrix(A, nrOfThreads);
            var watch = System.Diagnostics.Stopwatch.StartNew();

            for (int i = 0; i < nrOfThreads; i++)
            {
                int index = i;
                threads.Add(new Thread(() =>
                {
                    result[index] = MatrixMultiplication(workerMatrices[index], B, workerMatrices[index].Count, B[0].Count);
                }));
                threads[i].Start();
            }

            foreach (var thread in threads)
            {
                thread.Join();
            }

            var elapsedNs = watch.Elapsed.TotalNanoseconds;
            Console.WriteLine("Vreme izvrsenja: " + elapsedNs + " ns");
        }
    }

    static void Main(string[] args)
    {
        if (args.Length < 2)
        {
            Console.WriteLine("Invalid arguments");
            Environment.Exit(1);
        }

        var filename = args[0];
        var nrOfThreads = int.Parse(args[1]);
        var cSharpThread = new CSharpThread();

        cSharpThread.Start(filename, nrOfThreads);
    }
}