import android.icu.util.ULocale;
import android.icu.number.NumberFormatter;
import android.icu.text.DateFormat;

final class ICU32 {
    static String numero(int n) {
        ULocale destino = ULocale.forLanguageTag("es-MX");
        return NumberFormatter.withLocale(destino).format(n).toString();
    }
    static DateFormat fecha(ULocale destino) {
        return DateFormat.getDateInstance(DateFormat.SHORT, destino);
    }
}
