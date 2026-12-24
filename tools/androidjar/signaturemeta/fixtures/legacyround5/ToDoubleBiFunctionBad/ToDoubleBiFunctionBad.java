import java.util.function.ToDoubleBiFunction;
public class ToDoubleBiFunctionBad { public double f(ToDoubleBiFunction<String,Integer> v) { return v.applyAsDouble(Integer.valueOf(1),"a"); } }
