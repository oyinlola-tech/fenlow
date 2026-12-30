package io.fenlow.fenlow_mobile

import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "io.fenlow/integrity")
            .setMethodCallHandler { call, result ->
                if (call.method != "token") {
                    result.notImplemented()
                } else {
                    val nonce = call.arguments as? String
                    if (nonce == null) {
                        result.error("invalid_nonce", "Invalid integrity nonce", null)
                    } else {
                        AndroidIntegrity.request(applicationContext, nonce, result)
                    }
                }
            }
    }
}
