import java.util.function.Predicate;
public class PredicateGood { public boolean f(String x) { Predicate<String> p = new Predicate<String>() { public boolean test(String y) { return y != null; } }; return p.test(x); } }
