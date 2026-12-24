import java.util.function.BiPredicate;
public class BiPredicateGood { public boolean f(BiPredicate<String,Integer> p) { return p.test("ok",Integer.valueOf(1)); } }
