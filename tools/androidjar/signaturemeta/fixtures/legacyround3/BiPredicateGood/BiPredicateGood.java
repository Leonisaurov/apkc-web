import java.util.function.BiPredicate;
public class BiPredicateGood { public boolean f(BiPredicate<String,Integer> v) { return v.test("a",Integer.valueOf(1)); } }
