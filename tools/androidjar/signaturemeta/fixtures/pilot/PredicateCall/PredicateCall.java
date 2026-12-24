import java.util.function.Predicate;
public class PredicateCall {
 public boolean f(Predicate<String> p) { return p.test("value"); }
}
