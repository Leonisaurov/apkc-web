import java.util.concurrent.ConcurrentHashMap;
public class MapGood { public String f(ConcurrentHashMap<Integer,String> m){return m.getOrDefault(Integer.valueOf(1),"ok");} }
