import java.util.stream.IntStream;
import java.util.stream.Stream;
public class IntStreamBad { public Stream<String> f(IntStream s){return s.boxed();} }
