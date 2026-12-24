import java.util.concurrent.ConcurrentHashMap;
public class KeySetNoArgBad { public ConcurrentHashMap.KeySetView<Integer,String> f(ConcurrentHashMap<Integer,String> m){return m.keySet();} }
