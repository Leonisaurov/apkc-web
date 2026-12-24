import java.util.concurrent.ConcurrentHashMap;
public class MapBad { public String f(ConcurrentHashMap<Integer,String> m){return m.getOrDefault(Integer.valueOf(1),Integer.valueOf(2));} }
