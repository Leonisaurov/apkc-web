import java.util.Optional;
public class OptionalGood { public String f(Optional<String> v) { return v.orElse("a"); } }
