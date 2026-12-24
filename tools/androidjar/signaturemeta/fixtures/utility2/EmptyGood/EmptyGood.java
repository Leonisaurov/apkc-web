import java.util.Spliterator;
import java.util.Spliterators;
public class EmptyGood { public Spliterator<String> f() { return Spliterators.<String>emptySpliterator(); } }
