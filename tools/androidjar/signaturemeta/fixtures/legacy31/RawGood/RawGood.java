import java.util.Map;
import java.util.function.Function;
public class RawGood { public Object f(Map.Entry e, Function f){return f.apply(e.getValue());} }
