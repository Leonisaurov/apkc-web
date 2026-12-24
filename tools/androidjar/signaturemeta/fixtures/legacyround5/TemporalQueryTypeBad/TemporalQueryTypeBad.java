import java.time.temporal.TemporalQuery;
public class TemporalQueryTypeBad { public TemporalQuery<Integer> f(TemporalQuery<String> v) { return v; } }
