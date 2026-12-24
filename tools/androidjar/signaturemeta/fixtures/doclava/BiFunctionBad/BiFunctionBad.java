import java.util.function.BiFunction;
public class BiFunctionBad { public Integer f(BiFunction<String,String,Integer> p) { return p.apply("a",Integer.valueOf(1)); } }
