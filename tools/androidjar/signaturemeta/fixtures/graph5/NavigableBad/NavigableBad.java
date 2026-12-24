import java.util.NavigableMap;
import java.util.Map;
public class NavigableBad { public Map.Entry<String,Integer> f(NavigableMap<Integer,String> m){return m.firstEntry();} }
