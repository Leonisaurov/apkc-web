import java.util.stream.Collectors;
import java.util.stream.Collector;
public class JoiningGood { public Collector<CharSequence,?,String> f() { return Collectors.joining(); } }
