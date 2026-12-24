import java.util.WeakHashMap;
public class WeakBad { public Integer value(WeakHashMap<String,Integer> m) { return m.put("a","bad"); } }
