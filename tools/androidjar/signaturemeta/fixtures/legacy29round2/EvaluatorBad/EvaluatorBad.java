import android.animation.TypeEvaluator;
class EvaluatorBad {
    String evaluate(TypeEvaluator<String> evaluator) {
        return evaluator.evaluate(0.5f, Integer.valueOf(1), "last");
    }
}
