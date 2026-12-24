import java.util.concurrent.atomic.AtomicStampedReference;
public class AtomicStampedGood { public String f(AtomicStampedReference<String> v) { return v.getReference(); } }
