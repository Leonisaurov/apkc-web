import java.util.concurrent.ConcurrentLinkedDeque;
public class LinkedDequeBad { public Integer f(ConcurrentLinkedDeque<String> d){return d.peekFirst();} }
