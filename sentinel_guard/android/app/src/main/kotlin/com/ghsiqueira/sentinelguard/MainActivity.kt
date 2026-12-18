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
            getSystemService(NotificationManager::class.java).createNotificationChannels(listOf(
                NotificationChannel("login_requests", "Pedidos de login", NotificationManager.IMPORTANCE_HIGH),
                // Avisos que os seus apps conectados mandam (servidor fora do ar, backup que falhou...).
                NotificationChannel("notices", "Avisos dos seus apps", NotificationManager.IMPORTANCE_HIGH),
            ))
        }
    }

    override fun onResume() {
        super.onResume()
        // O app mostra o pedido por conta própria; o aviso de login já cumpriu o papel dele.
        // Os avisos dos apps ficam até você ler.
        getSystemService(NotificationManager::class.java).cancel("login", 0)
    }
}
