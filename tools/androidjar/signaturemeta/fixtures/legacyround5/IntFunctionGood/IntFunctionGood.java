import java.util.function.IntFunction;
public class IntFunctionGood { public String f(IntFunction<String> v) { return v.apply(1); } }
