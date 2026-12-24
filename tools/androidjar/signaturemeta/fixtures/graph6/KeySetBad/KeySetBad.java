import java.util.concurrent.ConcurrentHashMap;
public class KeySetBad { public ConcurrentHashMap.KeySetView<String,Integer> f(ConcurrentHashMap<Integer,String> m){return m.keySet("ok");} }
