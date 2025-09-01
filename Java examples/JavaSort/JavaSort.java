import java.io.*;
import java.nio.file.Files;
import java.nio.file.Paths;
import java.util.*;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;

public class JavaSort {

    private static int[] readFile(String filePath) {
        try {
            return Files.lines(Paths.get(filePath))
                    .flatMap(line -> Arrays.stream(line.trim().split("\\s")))
                    .mapToInt(Integer::parseInt)
                    .toArray();
        } catch (IOException e) {
            System.out.println("Error reading file: " + e.getMessage());
            return new int[0];
        }
    }

    public static void main(String[] args) throws IOException, InterruptedException {
        if (args.length != 2) {
            System.out.println("Usage: java JavaSort <input_file> <num_threads>");
            return;
        }

        String filePath = args[0];
        int nrOfThreads = Integer.parseInt(args[1]);

        int[] arr = readFile(filePath);

        int n = arr.length;

        long start = System.nanoTime();

        if (nrOfThreads == 0) {
            start = System.nanoTime();

            for (int phase = 0; phase < n; phase++) {
                for (int i = phase % 2; i < n - 1; i += 2) {
                    if (arr[i] > arr[i + 1]) {
                        int temp = arr[i];
                        arr[i] = arr[i + 1];
                        arr[i + 1] = temp;
                    }
                }
            }

            long end = System.nanoTime();
            System.out.println("Vreme izvrsenja (bez niti): " + (end - start) + " ns");
        } else {
            start = System.nanoTime();
            ExecutorService executor = Executors.newFixedThreadPool(nrOfThreads);

            for (int phase = 0; phase < n; phase++) {
                int currentPhase = phase;
                CountDownLatch latch = new CountDownLatch(nrOfThreads);

                for (int t = 0; t < nrOfThreads; t++) {
                    int threadId = t;
                    executor.execute(() -> {
                        int startIdx = threadId * (n / nrOfThreads);
                        int endIdx = (threadId == nrOfThreads - 1) ? n - 1 : startIdx + (n / nrOfThreads);

                        for (int i = startIdx + (currentPhase % 2); i < endIdx; i += 2) {
                            if (i + 1 < n && arr[i] > arr[i + 1]) {
                                int temp = arr[i];
                                arr[i] = arr[i + 1];
                                arr[i + 1] = temp;
                            }
                        }
                        latch.countDown();
                    });
                }
                latch.await();
            }
            
            executor.shutdown();
            long end = System.nanoTime();
            System.out.println("Vreme izvrsenja " + (end - start) + " ns");
        }
    }
}