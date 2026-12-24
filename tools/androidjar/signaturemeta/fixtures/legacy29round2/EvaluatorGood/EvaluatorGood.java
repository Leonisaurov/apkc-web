import android.animation.TypeEvaluator;
class EvaluatorGood {
    String evaluate(TypeEvaluator<String> evaluator) {
        return evaluator.evaluate(0.5f, "first", "last");
    }
}
