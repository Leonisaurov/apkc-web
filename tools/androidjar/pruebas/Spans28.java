import android.text.SpannableString;
import android.text.Spanned;
import android.text.SpannedString;

// Probar tipos concretos e interfaz pública con la misma clase genérica T.
final class Spans28 {
    static String[] mutable(SpannableString s) {
        char[] c=new char[1];
        s.getChars(0,1,c,0);
        return s.getSpans(s.getSpanStart(new Object()),s.length(),String.class);
    }
    static String[] inmutable(SpannedString s) {
        return s.getSpans(s.nextSpanTransition(0,1,null),s.length(),String.class);
    }
    static String[] interfaz(Spanned s) {
        return s.getSpans(0,s.length(),String.class);
    }
}
