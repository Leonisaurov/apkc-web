import java.util.concurrent.ConcurrentLinkedQueue;
public class QueueGood { public String f(ConcurrentLinkedQueue<String> q){q.offer("ok");return q.peek();} }
