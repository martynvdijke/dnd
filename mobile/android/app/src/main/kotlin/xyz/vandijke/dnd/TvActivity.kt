package xyz.vandijke.dnd

import android.os.Bundle
import android.view.WindowManager
import io.flutter.embedding.android.FlutterActivity

/// Android TV leanback entry point: boots straight into the read-only `/tv`
/// viewer and keeps the display awake while the table is on screen.
class TvActivity : FlutterActivity() {
    override fun getInitialRoute(): String = "/tv"

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
    }
}
