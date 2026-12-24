import java.util.function.Predicate;
public class PredicateBad { public boolean f(Predicate<String> v) { return v.test(Integer.valueOf(1)); } }
