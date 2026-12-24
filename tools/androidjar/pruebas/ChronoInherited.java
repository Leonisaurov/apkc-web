import java.time.chrono.*;
import java.time.temporal.*;
public final class ChronoInherited {
  String hijrah(HijrahDate d) { return d.toString(); }
  String japanese(JapaneseDate d) { return d.toString(); }
  String minguo(MinguoDate d) { return d.toString(); }
  String thai(ThaiBuddhistDate d) { return d.toString(); }
  long hijrah(HijrahDate d, Temporal t, TemporalUnit u) { return d.until(t,u); }
  long japanese(JapaneseDate d, Temporal t, TemporalUnit u) { return d.until(t,u); }
  long minguo(MinguoDate d, Temporal t, TemporalUnit u) { return d.until(t,u); }
  long thai(ThaiBuddhistDate d, Temporal t, TemporalUnit u) { return d.until(t,u); }
}
