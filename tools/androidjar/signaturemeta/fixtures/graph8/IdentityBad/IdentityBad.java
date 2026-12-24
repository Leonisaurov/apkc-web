import java.util.IdentityHashMap;
public class IdentityBad { public String value(IdentityHashMap<String,Integer> m) { return m.get("a"); } }
