import java.util.function.Predicate;
public class PredicateBad { public boolean f(Predicate<String> x) { return x.test(Integer.valueOf(1)); } }
