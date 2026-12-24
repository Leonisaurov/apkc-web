import java.util.Arrays;
public class ParallelSortBad { static class Other implements Comparable<Integer> { public int compareTo(Integer v) { return 0; } } public void f(Other[] x) { Arrays.parallelSort(x); } }
