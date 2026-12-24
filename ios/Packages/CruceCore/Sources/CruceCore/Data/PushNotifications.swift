import Foundation

/// Si la persona dejó que Cruce le mande notificaciones en este iPhone.
public enum PushPermission: Equatable, Sendable {
    /// iOS todavía no le ha preguntado.
    case notAsked
    case granted
    /// Dijo que no, o las apagó después en los Ajustes del iPhone. iOS no deja volver a preguntar.
    case denied
}

/// Las notificaciones de iOS. En la app lo implementa `SystemPush` (UserNotifications y UIKit).
public protocol PushSystem: Sendable {
    func permission() async -> PushPermission
    /// Le pregunta a la persona. Solo la primera vez muestra algo.
    func requestPermission() async -> PushPermission
    /// Le pide a Apple el identificador de este teléfono; llega aparte (`NotificationStore.received(token:)`).
    func register() async
    /// Este teléfono deja de recibir avisos, también sin red, hasta el próximo `register()`.
    func unregister() async
}

/// Los teléfonos y la preferencia de avisos en la base (`device_tokens` y `notification_preferences`).
/// Como en `AccountDirectory`, el `userID` tiene que ser el de la sesión abierta.
public protocol DeviceDirectory: Sendable {
    /// Guarda este teléfono a nombre de esa persona (`register_device`); si era de otra cuenta, deja de serlo.
    func register(token: String, for userID: UUID) async throws
    /// Borra este teléfono (`unregister_device`). Necesita la sesión todavía abierta.
    func unregister(token: String, for userID: UUID) async throws
    /// Si quiere los avisos de sus cruces. Sin nada guardado, sí.
    func notifiesMovements(for userID: UUID) async throws -> Bool
    func setNotifiesMovements(_ isOn: Bool, for userID: UUID) async throws
}

/// Lo que trae un aviso además del texto.
public enum PushPayload {
    /// El cruce del movimiento, para abrirlo al tocar el aviso.
    public static func cruceID(from userInfo: [AnyHashable: Any]) -> UUID? {
        (userInfo["ledger_id"] as? String).flatMap(UUID.init(uuidString:))
    }
}

// MARK: - En memoria

/// Las notificaciones de iOS en memoria, para pruebas y vistas previas: responde `answer` cuando le preguntan.
public actor InMemoryPushSystem: PushSystem {
    private var current: PushPermission
    private let answer: PushPermission
    /// Cuántas veces se le preguntó a la persona.
    public private(set) var requests = 0
    public private(set) var isRegistered = false

    public init(permission: PushPermission = .granted, answer: PushPermission = .granted) {
        current = permission
        self.answer = answer
    }

    public func permission() -> PushPermission { current }

    public func requestPermission() -> PushPermission {
        requests += 1
        if current == .notAsked { current = answer }
        return current
    }

    public func register() { isRegistered = true }
    public func unregister() { isRegistered = false }
    /// La persona cambió el permiso en los Ajustes del iPhone.
    public func set(permission: PushPermission) { current = permission }
}

/// Los teléfonos y las preferencias en memoria. `offline` falla enseguida; `hangs` no contesta hasta que cancelen.
public actor InMemoryDeviceDirectory: DeviceDirectory {
    public private(set) var devices: [String: UUID] = [:]
    public private(set) var preferences: [UUID: Bool]
    private var isOffline = false
    private var isHanging = false

    public init(preferences: [UUID: Bool] = [:]) {
        self.preferences = preferences
    }

    public func set(offline: Bool) { isOffline = offline }
    public func set(hangs: Bool) { isHanging = hangs }
    public func save(_ isOn: Bool, for userID: UUID) { preferences[userID] = isOn }

    public func register(token: String, for userID: UUID) async throws {
        try await connect()
        devices[token] = userID
    }

    public func unregister(token: String, for userID: UUID) async throws {
        try await connect()
        if devices[token] == userID { devices[token] = nil }
    }

    public func notifiesMovements(for userID: UUID) async throws -> Bool {
        try await connect()
        return preferences[userID] ?? true
    }

    public func setNotifiesMovements(_ isOn: Bool, for userID: UUID) async throws {
        try await connect()
        preferences[userID] = isOn
    }

    private func connect() async throws {
        if isHanging { try await Task.sleep(for: .seconds(60)) }
        if isOffline { throw URLError(.notConnectedToInternet) }
    }
}
