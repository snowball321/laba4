using BenchmarkDotNet.Attributes;
using BenchmarkDotNet.Running;
using System.Diagnostics;
using System.Runtime.InteropServices;

public enum Mode { Mutex, Semaphore, Barrier, SpinLock, SpinWait, Monitor }

[InProcess, WarmupCount(2), IterationCount(5)]
public class RaceBench
{
    [DllImport("race", EntryPoint = "run_race")]
    private static extern int Run(int threads, int steps, Mode mode);

    [ParamsAllValues]
    public Mode Primitive { get; set; }

    [Benchmark]
    public int Race()
    {
        int winner = Run(4, 1000, Primitive);
        if (winner < 0) throw new InvalidOperationException("Ошибка запуска гонки");
        return winner;
    }

    public static void Main()
    {
        Console.WriteLine("Stopwatch: 4 потока, 1000 шагов, медиана 11 гонок (мс)");
        var bench = new RaceBench();
        foreach (var mode in Enum.GetValues<Mode>())
        {
            bench.Primitive = mode;
            bench.Race();
            double[] times = new double[11];
            var timer = new Stopwatch();
            for (int i = 0; i < times.Length; ++i)
            {
                timer.Restart();
                bench.Race();
                timer.Stop();
                times[i] = timer.Elapsed.TotalMilliseconds;
            }
            Array.Sort(times);
            Console.WriteLine($"{mode,-12} {times[5]:F3}");
        }
        var summary = BenchmarkRunner.Run<RaceBench>();
        if (summary.Reports.Count(r => r.Success) != 6) Environment.ExitCode = 1;
    }
}
