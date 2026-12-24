import java.util.function.IntUnaryOperator;
public class DefaultArgumentBad { public IntUnaryOperator f(IntUnaryOperator a){return a.andThen("wrong");} }
