import java.time.LocalTime;
import java.time.temporal.TemporalQuery;
public class QueryBad { public Integer f(LocalTime t, TemporalQuery<String> q) { return t.query(q); } }
