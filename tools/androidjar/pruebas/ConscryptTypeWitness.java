// Prueba de compilación de nombres públicos, sin uso de red ni implementación.
final class ConscryptTypeWitness {
    static Class<?>[] publicTypes() {
        return new Class<?>[]{android.net.ssl.SSLEngines.class, android.net.ssl.SSLSockets.class};
    }
}
