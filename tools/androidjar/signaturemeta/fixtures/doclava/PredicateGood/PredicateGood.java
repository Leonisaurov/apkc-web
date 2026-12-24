import java.util.function.Predicate;
public class PredicateGood { public boolean f(Predicate<String> p) { return p.test("ok"); } }
