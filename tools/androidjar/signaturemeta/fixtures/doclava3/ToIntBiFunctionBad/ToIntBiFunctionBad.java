import java.util.function.ToIntBiFunction;
public class ToIntBiFunctionBad { public int f(ToIntBiFunction<String,Integer> v) { return v.applyAsInt(Integer.valueOf(1),"a"); } }
