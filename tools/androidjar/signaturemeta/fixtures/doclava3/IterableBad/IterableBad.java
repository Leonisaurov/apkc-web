import java.lang.Iterable;
public class IterableBad { public Integer f(Iterable<String> v) { return v.iterator().next(); } }
