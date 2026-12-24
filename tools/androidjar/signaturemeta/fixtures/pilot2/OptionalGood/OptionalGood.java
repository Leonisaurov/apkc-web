import java.util.Optional;
public class OptionalGood { public String f(Optional<String> o) { return o.orElse("ok"); } }
