import java.util.Optional;
public class OptionalBad { public String f(Optional<String> v) { return v.orElse(Integer.valueOf(1)); } }
