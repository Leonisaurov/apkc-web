import java.util.Spliterator;
import java.util.function.Consumer;
public class SpliteratorGood { public boolean f(Spliterator<String> s, Consumer<String> c) { return s.tryAdvance(c); } }
