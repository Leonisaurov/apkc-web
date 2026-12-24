import java.util.concurrent.atomic.AtomicMarkableReference;
public class AtomicMarkableBad { public Integer f(AtomicMarkableReference<String> v) { return v.getReference(); } }
