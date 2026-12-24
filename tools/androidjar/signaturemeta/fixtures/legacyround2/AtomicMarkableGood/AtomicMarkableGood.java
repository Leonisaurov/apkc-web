import java.util.concurrent.atomic.AtomicMarkableReference;
public class AtomicMarkableGood { public String f(AtomicMarkableReference<String> v) { return v.getReference(); } }
