import java.util.HashMap;
public class HashMapGood { public String f() { HashMap<Integer,String> m=new HashMap<Integer,String>(); m.put(Integer.valueOf(1),"ok"); return m.get(Integer.valueOf(1)); } }
