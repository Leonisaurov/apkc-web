import java.util.Spliterators.AbstractSpliterator;
import java.util.Spliterator;
public class AbstractSplitTypeBad { public Spliterator<Integer> f(AbstractSpliterator<String> v) { return v; } }
