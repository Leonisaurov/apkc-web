// Verifica que javac puede nombrar un tipo público, sin instanciarlo.
final class IkeTypeWitness {
    static Class<android.net.ipsec.ike.IkeSessionConfiguration> publicType() {
        return android.net.ipsec.ike.IkeSessionConfiguration.class;
    }
}
