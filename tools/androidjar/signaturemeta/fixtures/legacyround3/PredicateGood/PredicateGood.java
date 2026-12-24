import java.util.function.Predicate;
public class PredicateGood { public boolean f(Predicate<String> v) { return v.test("a"); } }
