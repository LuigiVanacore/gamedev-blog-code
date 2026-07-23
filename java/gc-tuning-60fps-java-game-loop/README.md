# GC Tuning for a 60 FPS Java Game Loop

Code for the article "GC Tuning for a 60 FPS Java Game Loop", not online yet.

A loop paced to 60 frames per second that makes garbage in every frame, to compare the
collectors of the JVM. The argument is the garbage per frame, in KB. One run takes about 30 seconds.

```sh
java -XX:+UseG1GC -Xmx512m GcProbe.java 1024
java -XX:+UseZGC -Xmx512m GcProbe.java 1024
java -XX:+UseParallelGC -Xmx512m GcProbe.java 1024
java -XX:+UseSerialGC -Xmx512m GcProbe.java 1024
```

## Java collectors — paced 60 FPS loop, 1,200 frames, `-Xmx512m`

Temurin 25.0.3+9 LTS. "Work per frame" excludes the sleep to the frame deadline.

At 1 MB/frame (60 MB/s):

| Collector | p50 | p99 | p99.9 | max | Collections | GC time |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | 0.172 ms | 1.203 ms | 3.199 ms | 4.890 ms | 16 | 29 ms |
| ZGC | 0.189 ms | 0.609 ms | 0.993 ms | 1.240 ms | 82 | 205 ms |
| Parallel | 0.158 ms | 0.477 ms | 1.292 ms | 1.799 ms | 8 | 5 ms |
| Serial | 0.157 ms | 1.050 ms | 6.654 ms | 8.356 ms | 21 | 43 ms |

At 4 MB/frame (240 MB/s):

| Collector | p50 | p99 | p99.9 | max | Collections | GC time |
| --- | --- | --- | --- | --- | --- | --- |
| G1 | 0.554 ms | 1.942 ms | 2.280 ms | 2.567 ms | 39 | 44 ms |
| ZGC | 0.542 ms | 1.190 ms | 1.619 ms | 2.753 ms | 142 | 297 ms |
| Parallel | 0.509 ms | 2.234 ms | 3.097 ms | 3.221 ms | 64 | 75 ms |
| Serial | 0.554 ms | 2.259 ms | 2.472 ms | 2.511 ms | 86 | 100 ms |

Missed frames: **0 / 1200 in all eight runs.**

Measured on an Intel Core Ultra 5 225U, Windows 11. Your numbers will differ.
