import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

/**
 * Simulates a game loop. Run it with:
 *
 *   java -Xmx512m GcProbe.java 1024
 *
 * The argument is KB of garbage allocated per frame.
 *
 * The loop runs flat out, without waiting for the next frame.
 */
public class GcProbe {

    static final int ENTITIES = 20_000;
    static final int FRAMES = 1_200;        // 20 seconds at 60 FPS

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

        long[] workNs = new long[FRAMES];
        long wallStart = System.nanoTime();

        for (int f = 0; f < FRAMES; f++) {
            long t0 = System.nanoTime();
            frame(f, garbageKB);
            workNs[f] = System.nanoTime() - t0;
        }
        long wallNs = System.nanoTime() - wallStart;

        report(garbageKB, workNs, wallNs);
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

    static void report(int garbageKB, long[] workNs, long wallNs) {

        System.out.printf("%5d KB/frame | frames %d%n",
                garbageKB, workNs.length);
        System.out.printf("    work %.3f ms per frame on average%n", Arrays.stream(workNs).average().orElse(0) / 1e6);
        System.out.printf("    wall %.1f s   [sink %.0f]%n%n",
                wallNs / 1e9, sinkSum);
    }
}
