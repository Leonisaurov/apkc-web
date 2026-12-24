import java.util.function.Predicate;
public class PredicateNamed implements Predicate<String> {
 public boolean test(String s) { return s != null; }
}
