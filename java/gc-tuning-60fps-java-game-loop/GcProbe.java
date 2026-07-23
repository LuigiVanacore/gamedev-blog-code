import java.lang.management.GarbageCollectorMXBean;
import java.lang.management.ManagementFactory;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/**
 * Simulates a real-cadence 60 FPS game loop and reports how often the frame
 * deadline is missed, plus GC activity. Run once per collector:
 *
 *   java -XX:+UseG1GC -Xmx512m GcProbe.java 1024
 *
 * The argument is KB of garbage allocated per frame.
 *
 * The loop is paced to a real 16.667 ms budget rather than run flat out: a game
 * has slack between frames, and concurrent collectors are allowed to use it.
 * Running unpaced inflates the allocation rate by ~70x and makes every collector
 * look worse than it is.
 */
public class GcProbe {

    static final int ENTITIES = 20_000;
    static final int FRAMES = 1_200;        // 20 seconds at 60 FPS
    static final int WARMUP_FRAMES = 600;   // let C2 compile the hot path
    static final long FRAME_BUDGET_NS = 16_667_000L;

    // Struct of arrays: one flat array for each field.
    static float[] posX = new float[ENTITIES];
    static float[] posY = new float[ENTITIES];
    static float[] velX = new float[ENTITIES];
    static float[] velY = new float[ENTITIES];

    // Sinks: keep the JIT from deleting work whose result is never read.
    static byte[] sinkBytes;
    static List<float[]> sinkList;
    static double sinkSum;

    public static void main(String[] args) throws Exception {
        int garbageKB = args.length > 0 ? Integer.parseInt(args[0]) : 0;

        for (int i = 0; i < ENTITIES; i++) {
            posX[i] = i;
            posY[i] = i;
            velX[i] = 1f;
            velY[i] = 0.5f;
        }

        for (int f = 0; f < WARMUP_FRAMES; f++) {
            frame(f, garbageKB);
        }

        long gcCountBefore = totalGcCount();
        long gcTimeBefore = totalGcTimeMs();

        long[] workNs = new long[FRAMES];
        long wallStart = System.nanoTime();
        long next = wallStart + FRAME_BUDGET_NS;

        for (int f = 0; f < FRAMES; f++) {
            long t0 = System.nanoTime();
            frame(f, garbageKB);
            workNs[f] = System.nanoTime() - t0;

            sleepUntil(next);
            next += FRAME_BUDGET_NS;
        }
        long wallNs = System.nanoTime() - wallStart;

        report(gcName(), garbageKB, workNs, wallNs,
                totalGcCount() - gcCountBefore, totalGcTimeMs() - gcTimeBefore);
    }

    /** Sleep coarsely, then spin the last stretch: Thread.sleep alone is far too imprecise on Windows. */
    static void sleepUntil(long deadlineNs) throws InterruptedException {
        long remaining = deadlineNs - System.nanoTime();
        if (remaining > 2_000_000L) {
            Thread.sleep((remaining - 1_500_000L) / 1_000_000L);
        }
        while (System.nanoTime() < deadlineNs) {
            Thread.onSpinWait();
        }
    }

    static void frame(int f, int garbageKB) {
        for (int i = 0; i < ENTITIES; i++) {
            posX[i] += velX[i];
            posY[i] += velY[i];
        }
        sinkSum += posX[0];

        if (garbageKB > 0) {
            byte[] b = new byte[garbageKB * 1024];
            b[0] = (byte) f;
            sinkBytes = b;

            // Pointer-rich garbage is the expensive kind: the collector has to
            // trace every one of these.
            int count = (garbageKB * 1024) / 256;
            List<float[]> refs = new ArrayList<>(count);
            for (int i = 0; i < count; i++) {
                refs.add(new float[]{i, f});
            }
            sinkList = refs;
        }
    }

    static String gcName() {
        for (GarbageCollectorMXBean b : ManagementFactory.getGarbageCollectorMXBeans()) {
            String n = b.getName();
            if (n.startsWith("G1")) return "G1";
            if (n.startsWith("ZGC")) return "ZGC (generational)";
            if (n.startsWith("PS")) return "Parallel";
            if (n.equals("Copy")) return "Serial";
        }
        return "unknown";
    }

    static long totalGcCount() {
        long n = 0;
        for (GarbageCollectorMXBean b : ManagementFactory.getGarbageCollectorMXBeans()) {
            long c = b.getCollectionCount();
            if (c > 0) n += c;
        }
        return n;
    }

    static long totalGcTimeMs() {
        long t = 0;
        for (GarbageCollectorMXBean b : ManagementFactory.getGarbageCollectorMXBeans()) {
            long c = b.getCollectionTime();
            if (c > 0) t += c;
        }
        return t;
    }

    static void report(String gc, int garbageKB, long[] workNs, long wallNs, long gcCount, long gcTimeMs) {
        long[] sorted = workNs.clone();
        Arrays.sort(sorted);

        int missed = 0;
        for (long ns : workNs) if (ns > FRAME_BUDGET_NS) missed++;

        double allocMBs = (garbageKB / 1024.0) * 60.0;

        System.out.printf("%-20s | %5d KB/frame (%.0f MB/s) | frames %d%n",
                gc, garbageKB, allocMBs, workNs.length);
        System.out.printf("    work per frame  p50 %6.3f ms   p99 %6.3f ms   p99.9 %6.3f ms   max %7.3f ms%n",
                pct(sorted, 0.50) / 1e6, pct(sorted, 0.99) / 1e6,
                pct(sorted, 0.999) / 1e6, sorted[sorted.length - 1] / 1e6);
        System.out.printf("    over 16.67ms    %d / %d (%.2f%%)   |   GC: %d collections, %d ms total%n",
                missed, workNs.length, 100.0 * missed / workNs.length, gcCount, gcTimeMs);
        System.out.printf("    wall %.1f s (target %.1f s)   [sink %.0f]%n%n",
                wallNs / 1e9, workNs.length * FRAME_BUDGET_NS / 1e9, sinkSum);
    }

    static long pct(long[] sorted, double p) {
        return sorted[(int) ((sorted.length - 1) * p)];
    }
}
