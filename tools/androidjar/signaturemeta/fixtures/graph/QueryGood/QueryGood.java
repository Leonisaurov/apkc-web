import java.time.LocalTime;
import java.time.temporal.TemporalQuery;
public class QueryGood { public String f(LocalTime t, TemporalQuery<String> q) { return t.query(q); } }
