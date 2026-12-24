import java.util.function.Function;
public class FunctionGood { public Integer f(Function<String,Integer> f){return f.apply("ok");} }
