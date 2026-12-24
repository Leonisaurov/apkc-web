import java.util.function.ToIntFunction;
public class IntFunctionBad { public int f(ToIntFunction<String> c) { return c.applyAsInt(Integer.valueOf(1)); } }
