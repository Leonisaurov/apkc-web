import android.app.LoaderManager;
import android.content.Loader;
class LoaderCallbacksBad {
    void finish(LoaderManager.LoaderCallbacks<String> callbacks, Loader<String> loader) {
        callbacks.onLoadFinished(loader, Integer.valueOf(1));
    }
}
