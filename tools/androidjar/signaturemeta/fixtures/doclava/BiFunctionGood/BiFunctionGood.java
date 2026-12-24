import java.util.function.BiFunction;
public class BiFunctionGood { public Integer f(BiFunction<String,String,Integer> p) { return p.apply("a","b"); } }
