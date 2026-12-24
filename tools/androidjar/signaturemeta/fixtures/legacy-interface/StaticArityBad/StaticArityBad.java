import java.util.function.IntUnaryOperator;
public class StaticArityBad { public IntUnaryOperator f(){return IntUnaryOperator.identity(1);} }
