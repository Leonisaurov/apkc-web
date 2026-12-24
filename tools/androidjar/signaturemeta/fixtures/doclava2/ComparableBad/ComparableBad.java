public class ComparableBad { public int f(Comparable<String> c) { return c.compareTo(Integer.valueOf(1)); } }
