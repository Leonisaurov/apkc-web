import java.util.EventListenerProxy;
import java.util.EventListener;
public class EventProxyBad { public String f(EventListenerProxy<EventListener> v) { return v.getListener(); } }
