import java.util.Map;
public class MapGood { public String f(Map<Integer,String> xs) { xs.put(Integer.valueOf(1),"ok"); return xs.get(Integer.valueOf(1)); } }
