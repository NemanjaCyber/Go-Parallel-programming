import java.io.*;
import java.math.BigInteger;
import java.nio.file.*;
import java.util.*;

public class JavaArray {
    private static BigInteger result = BigInteger.ONE;
    private static final Object lock = new Object();

    private static int[] readFile(String filePath) {
        try {
            return Files.lines(Paths.get(filePath))
                    .flatMap(line -> Arrays.stream(line.trim().split("\\s")))
                    .mapToInt(Integer::parseInt)
                    .toArray();
        } catch (IOException e) {
            System.out.println("Error reading file" + e.getMessage());
            return new int[0];
        }
    }

    private static void product(int[] array) {
        for (int num : array) {
            result = result.multiply(BigInteger.valueOf(num));
        }
    }

    private static List<int[]> splitArray(int[] array, int arrayLen, int nrOfThreads) {
        List<int[]> segments = new ArrayList<>();
        int splitSize = arrayLen / nrOfThreads;

        for (int i = 0; i < nrOfThreads; i++) {
            int startIdx = i * splitSize;
            int endIdx = startIdx + splitSize;

            int[] segment = Arrays.copyOfRange(array, startIdx, endIdx);
            segments.add(segment);
        }
        return segments;
    }

    public static void main(String[] args) throws InterruptedException {
        if (args.length < 2) {
            System.out.println("Invalid arguments");
            return;
        }

        String filePath = args[0];
        int nrOfThreads = Integer.parseInt(args[1]);

        int[] array = readFile(filePath);

        int arrayLen = array.length;

        if (nrOfThreads == 0) {
            long start = System.nanoTime();
            product(array);
            long end = System.nanoTime();

            System.out.println("Vreme izvrsenja: " + (end - start) + " ns");
        } else {
            List<int[]> segments = splitArray(array, arrayLen, nrOfThreads);
            Thread[] threads = new Thread[nrOfThreads];

            long start = System.nanoTime();

            for (int i = 0; i < nrOfThreads; i++) {
                threads[i] = new Thread(new PartialProduct(segments.get(i)));
                threads[i].start();
            }

            for (Thread thread : threads) {
                if (thread != null) {
                    thread.join();
                }
            }
            long end = System.nanoTime();

            System.out.println("Vreme izvrsenja: " + (end - start) + " ns");
        }
    }

    static class PartialProduct implements Runnable {
        private final int[] segment;

        public PartialProduct(int[] segment) {
            this.segment = segment;
        }

        @Override
        public void run() {
            BigInteger partialResult = BigInteger.ONE;

            for (int num : segment) {
                partialResult = partialResult.multiply(BigInteger.valueOf(num));
            }

            synchronized (lock) {
                result = result.multiply(partialResult);
            }
        }
    }
}