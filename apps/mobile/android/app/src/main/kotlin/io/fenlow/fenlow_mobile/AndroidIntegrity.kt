package io.fenlow.fenlow_mobile

import android.content.Context
import com.google.android.play.core.integrity.IntegrityManagerFactory
import com.google.android.play.core.integrity.IntegrityTokenRequest
import io.flutter.plugin.common.MethodChannel

object AndroidIntegrity {
    fun request(context: Context, nonce: String, result: MethodChannel.Result) {
        val request = IntegrityTokenRequest.builder().setNonce(nonce).build()
        IntegrityManagerFactory.create(context).requestIntegrityToken(request)
            .addOnSuccessListener { result.success(it.token()) }
            .addOnFailureListener { result.error("integrity_unavailable", "Device verification unavailable", null) }
    }
}
