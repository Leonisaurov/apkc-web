import java.util.Optional;
public class OptionalBad { public String f(Optional<String> o) { return o.orElse(Integer.valueOf(1)); } }
