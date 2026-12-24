// Compile-only declarations. No PDF files, renderer activation or services.
public final class PDF35PublicWitness {
    android.graphics.pdf.RenderParams params;
    android.graphics.pdf.PdfRendererPreV.Page page;
    android.graphics.pdf.PdfRenderer.Page rendererPage;
    String text(android.graphics.pdf.content.PdfPageTextContent content) {
        return content.getText();
    }
    int index(android.graphics.pdf.models.PageMatchBounds match) {
        return match.getTextStartIndex();
    }
}
