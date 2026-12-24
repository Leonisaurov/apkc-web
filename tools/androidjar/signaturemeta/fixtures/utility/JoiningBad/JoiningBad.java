import java.util.stream.Collectors;
import java.util.stream.Collector;
public class JoiningBad { public Collector<CharSequence,?,Integer> f() { return Collectors.joining(); } }
