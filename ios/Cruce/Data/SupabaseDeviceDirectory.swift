import CruceCore
import Foundation
import Supabase

/// Este teléfono y la preferencia de avisos en Supabase. Los teléfonos solo se escriben con las funciones de la base: con
/// una sesión nadie los puede leer.
struct SupabaseDeviceDirectory: DeviceDirectory {
    let client: SupabaseClient
    /// A qué app le llegan los avisos (`apns-topic`): cada ambiente tiene su identificador.
    var topic = Bundle.main.bundleIdentifier ?? ""

    private struct Preference: Codable {
        let userID: UUID
        let movements: Bool

        enum CodingKeys: String, CodingKey {
            case userID = "user_id"
            case movements
        }
    }

    func register(token: String, for userID: UUID) async throws {
        try await client.rpc("register_device", params: ["p_token": token, "p_topic": topic]).execute()
    }

    func unregister(token: String, for userID: UUID) async throws {
        try await client.rpc("unregister_device", params: ["p_token": token]).execute()
    }

    func notifiesMovements(for userID: UUID) async throws -> Bool {
        let rows: [Preference] =
            try await client
            .from("notification_preferences")
            .select()
            .eq("user_id", value: userID)
            .execute()
            .value
        return rows.first?.movements ?? true
    }

    func setNotifiesMovements(_ isOn: Bool, for userID: UUID) async throws {
        try await client
            .from("notification_preferences")
            .upsert(Preference(userID: userID, movements: isOn), onConflict: "user_id")
            .execute()
    }
}
