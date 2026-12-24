import java.util.Arrays;
public class CompareBad { static class Other implements Comparable<Integer> { public int compareTo(Integer v) { return 0; } } public int f(Other[] x,Other[] y) { return Arrays.compare(x,y); } }
