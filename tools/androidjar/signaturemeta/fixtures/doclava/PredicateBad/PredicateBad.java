import java.util.function.Predicate;
public class PredicateBad { public boolean f(Predicate<String> p) { return p.test(Integer.valueOf(1)); } }
