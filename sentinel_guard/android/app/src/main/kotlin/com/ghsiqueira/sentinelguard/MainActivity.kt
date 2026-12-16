package com.ghsiqueira.sentinelguard

import android.app.NotificationChannel
import android.app.NotificationManager
import android.os.Build
import android.os.Bundle
import io.flutter.embedding.android.FlutterFragmentActivity

class MainActivity : FlutterFragmentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Importância alta faz o aviso aparecer sobre a tela. O id é o que o servidor envia.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            getSystemService(NotificationManager::class.java).createNotificationChannel(
                NotificationChannel("login_requests", "Pedidos de login", NotificationManager.IMPORTANCE_HIGH)
            )
        }
    }

    override fun onResume() {
        super.onResume()
        // O app mostra o pedido por conta própria; o aviso já cumpriu o papel dele.
        getSystemService(NotificationManager::class.java).cancelAll()
    }
}
