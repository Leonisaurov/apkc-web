import java.util.concurrent.atomic.AtomicStampedReference;
public class AtomicStampedBad { public Integer f(AtomicStampedReference<String> v) { return v.getReference(); } }
