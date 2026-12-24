import java.util.Spliterator;
import java.util.Spliterators;
public class EmptyBad { public Spliterator<String> f() { return Spliterators.<Integer>emptySpliterator(); } }
