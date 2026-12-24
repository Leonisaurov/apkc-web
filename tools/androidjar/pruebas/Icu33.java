import android.icu.text.DateFormat;
import android.icu.util.ULocale;

class Icu33 {
    DateFormat fecha() {
        return DateFormat.getDateInstance(DateFormat.SHORT, new ULocale("es_MX"));
    }
}
