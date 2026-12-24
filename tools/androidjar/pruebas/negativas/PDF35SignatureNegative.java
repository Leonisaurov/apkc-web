// Invalid return type on a public metadata getter.
public final class PDF35SignatureNegative {
    int text(android.graphics.pdf.content.PdfPageTextContent content) {
        return content.getText();
    }
}
