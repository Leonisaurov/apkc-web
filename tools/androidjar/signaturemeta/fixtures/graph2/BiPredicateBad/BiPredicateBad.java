import java.util.function.BiPredicate;
public class BiPredicateBad { public boolean f(BiPredicate<String,Integer> p) { return p.test(Integer.valueOf(1),"wrong"); } }
