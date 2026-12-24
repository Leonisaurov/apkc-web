import java.util.concurrent.CopyOnWriteArrayList;
public class CowGood { public String f(CopyOnWriteArrayList<String> l){l.add("ok");return l.get(0);} }
