import java.util.EventListenerProxy;
import java.util.EventListener;
public class EventProxyGood { public EventListener f(EventListenerProxy<EventListener> v) { return v.getListener(); } }
