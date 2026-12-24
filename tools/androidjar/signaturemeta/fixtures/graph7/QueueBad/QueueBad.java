import java.util.concurrent.ConcurrentLinkedQueue;
public class QueueBad { public void f(ConcurrentLinkedQueue<String> q){q.offer(Integer.valueOf(1));} }
