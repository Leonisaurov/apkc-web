import java.util.concurrent.ConcurrentHashMap;
public class KeySetGood { public ConcurrentHashMap.KeySetView<Integer,String> f(ConcurrentHashMap<Integer,String> m){return m.keySet("ok");} }
