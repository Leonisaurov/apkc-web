import java.util.function.Function;
public class FunctionDefaultGood implements Function<String,Integer> { public Integer apply(String s){return Integer.valueOf(1);} public Function<String,Integer> f(){return this.andThen(Function.identity());} }
