import java.util.function.Function;
public class FunctionBad { public Integer f(Function<String,Integer> f){return f.apply(Integer.valueOf(1));} }
