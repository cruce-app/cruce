import CruceCore
import OSLog
import UIKit
import UserNotifications

/// Las notificaciones de iOS: el permiso y el registro con Apple.
struct SystemPush: PushSystem {
    func permission() async -> PushPermission {
        switch await UNUserNotificationCenter.current().notificationSettings().authorizationStatus {
        case .notDetermined: .notAsked
        case .denied: .denied
        default: .granted
        }
    }

    func requestPermission() async -> PushPermission {
        _ = try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .sound])
        return await permission()
    }

    func register() async {
        await MainActor.run { UIApplication.shared.registerForRemoteNotifications() }
    }

    func unregister() async {
        await MainActor.run { UIApplication.shared.unregisterForRemoteNotifications() }
    }
}

/// Recibe de iOS el identificador del teléfono y los avisos que se tocan, y se los pasa al `NotificationStore`. Un aviso
/// puede abrir la app antes de que existan los stores: lo que llega antes de `connect(to:)` espera aquí.
final class PushDelegate: NSObject, UIApplicationDelegate, UNUserNotificationCenterDelegate {
    private var store: NotificationStore?
    private var waitingToken: Data?
    private var waitingCruceID: UUID?

    @MainActor
    func connect(to store: NotificationStore) {
        self.store = store
        if let token = waitingToken { deliver(token: token) }
        if let id = waitingCruceID { store.tapped(cruceID: id) }
        waitingToken = nil
        waitingCruceID = nil
    }

    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil
    ) -> Bool {
        // Tiene que estar antes de terminar de arrancar; si no, se pierde el aviso que abrió la app.
        UNUserNotificationCenter.current().delegate = self
        return true
    }

    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken token: Data) {
        deliver(token: token)
    }

    func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: Error) {
        // Sin red, o una app firmada sin la capacidad Push Notifications. Se vuelve a intentar en el próximo arranque.
        Logger(subsystem: Bundle.main.bundleIdentifier ?? "cruce", category: "push")
            .error("No se pudo registrar el teléfono: \(error.localizedDescription, privacy: .public)")
    }

    @MainActor
    private func deliver(token: Data) {
        guard let store else {
            waitingToken = token
            return
        }
        Task { await store.received(token: token) }
    }

    /// Con la app abierta no se muestra el aviso: el tiempo real ya cambia la pantalla.
    func userNotificationCenter(
        _ center: UNUserNotificationCenter, willPresent notification: UNNotification
    ) async -> UNNotificationPresentationOptions { [] }

    @MainActor
    func userNotificationCenter(
        _ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse
    ) async {
        guard let id = PushPayload.cruceID(from: response.notification.request.content.userInfo) else { return }
        if let store {
            store.tapped(cruceID: id)
        } else {
            waitingCruceID = id
        }
    }
}
