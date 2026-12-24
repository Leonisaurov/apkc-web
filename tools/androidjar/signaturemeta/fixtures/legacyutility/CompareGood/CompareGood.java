import java.util.Objects;
import java.util.Comparator;
public class CompareGood { public int f(Comparator<String> c) { return Objects.compare("a","b",c); } }
