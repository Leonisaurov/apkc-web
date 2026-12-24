import java.util.Objects;
import java.util.Comparator;
public class CompareBad { public int f(Comparator<Integer> c) { return Objects.compare("a","b",c); } }
