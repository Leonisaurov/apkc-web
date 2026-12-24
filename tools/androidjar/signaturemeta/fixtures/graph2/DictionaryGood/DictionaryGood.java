import java.util.Dictionary;
public class DictionaryGood { public String f(Dictionary<Integer,String> d) { d.put(Integer.valueOf(1),"ok"); return d.get(Integer.valueOf(1)); } }
