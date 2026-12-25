import Foundation
import Observation

/// Las notificaciones push de quien tiene la sesión: el permiso, el registro de este teléfono, el switch de Ajustes y el
/// cruce que hay que abrir al tocar un aviso. Quién recibe cada aviso y qué dice lo decide el backend.
@MainActor
@Observable
public final class NotificationStore {
    public private(set) var permission: PushPermission
    /// "Cuando alguien anote un gasto": vale para toda la cuenta, en todos sus cruces y teléfonos.
    public private(set) var notifiesMovements = true
    /// El último cambio del switch no se pudo guardar y volvió a como estaba.
    public private(set) var preferenceFailed = false
    /// Hay un cambio del switch en camino.
    public private(set) var isSavingPreference = false
    /// El cruce de un aviso que se tocó y todavía no se abre.
    public private(set) var pendingCruceID: UUID?

    private let session: SessionStore
    private let system: any PushSystem
    private let devices: any DeviceDirectory
    private let defaults: UserDefaults
    /// Lo máximo que espera el cierre de sesión a que la base borre el teléfono.
    private let signOutLimit: Duration

    /// El identificador de este teléfono. No se guarda en disco: Apple pide leerlo en cada arranque.
    private var token: String?
    private var registration: Task<Void, Never>?
    private var isAsking = false
    private var isSigningOut = false
    /// Cuenta los cambios del switch, para no pisar uno nuevo con una lectura vieja.
    private var preferenceChanges = 0

    private static let ownerKey = "push.owner"
    /// A nombre de quién quedó este teléfono en la base. Si se cierra la sesión sin red, sigue a nombre de esa persona
    /// hasta que otra lo registre.
    private var owner: String? {
        get { defaults.string(forKey: Self.ownerKey) }
        set { defaults.set(newValue, forKey: Self.ownerKey) }
    }

    public init(
        session: SessionStore, system: any PushSystem, devices: any DeviceDirectory,
        permission: PushPermission = .notAsked, defaults: UserDefaults = .standard,
        signOutLimit: Duration = .seconds(3)
    ) {
        self.session = session
        self.system = system
        self.devices = devices
        self.permission = permission
        self.defaults = defaults
        self.signOutLimit = signOutLimit
    }

    // MARK: - Permiso y registro

    /// Pone todo al día: se llama al arrancar, al volver a la app y cuando cambian la sesión o los cruces. Pide el permiso
    /// solo la primera vez que hay un inicio con un cruce abierto.
    public func sync() async {
        guard session.isReady, !isAsking, !isSigningOut else { return }
        guard session.userID != nil else {
            // La sesión se perdió sin pasar por `signOut`: este teléfono no puede seguir recibiendo sus avisos.
            if owner != nil { await system.unregister() }
            return
        }
        permission = await system.permission()
        if permission == .notAsked, session.phase == .main, !session.openCruces.isEmpty, !isAsking {
            isAsking = true
            permission = await system.requestPermission()
            isAsking = false
        }
        if permission == .granted, session.userID != nil, !isSigningOut { await system.register() }
        await loadPreference()
    }

    /// Apple entregó el identificador de este teléfono: se guarda a nombre de quien tiene la sesión.
    public func received(token data: Data) async {
        guard let user = session.userID, !isSigningOut else { return }
        let token = data.map { String(format: "%02x", $0) }.joined()
        self.token = token
        let previous = registration
        let task = Task {
            await previous?.value
            guard !Task.isCancelled else { return }
            do {
                try await devices.register(token: token, for: user)
                owner = user.uuidString
            } catch {
                // Se reintenta en el próximo arranque. Pero si el teléfono sigue a nombre de otra cuenta, mejor ningún
                // aviso que los de otra persona.
                if let owner, owner != user.uuidString { await system.unregister() }
            }
        }
        registration = task
        await task.value
    }

    /// Cierra la sesión sin que este teléfono siga recibiendo sus avisos. `close` la cierra de verdad: borrar el teléfono
    /// de la base necesita la sesión todavía abierta.
    public func signOut(closing close: () async -> Void) async {
        isSigningOut = true
        defer { isSigningOut = false }
        let pending = registration
        registration = nil
        pending?.cancel()
        // Primero iOS, que funciona sin red.
        await system.unregister()
        if let user = session.userID, let token {
            let devices = devices
            let isGone = await answer(within: signOutLimit) {
                // Un registro en camino volvería a guardar el teléfono después de borrarlo.
                await pending?.value
                return (try? await devices.unregister(token: token, for: user)) != nil
            }
            if isGone { owner = nil }
        }
        await close()
        forget()
    }

    /// La cuenta ya se borró, con sus teléfonos y su preferencia: solo falta este iPhone.
    public func accountDeleted() async {
        await system.unregister()
        owner = nil
        forget()
    }

    private func forget() {
        token = nil
        notifiesMovements = true
        preferenceFailed = false
        pendingCruceID = nil
    }

    /// Lo que contesta `request`, o `false` si no contesta a tiempo. No la espera aunque ignore la cancelación.
    private func answer(within limit: Duration, _ request: @escaping () async -> Bool) async -> Bool {
        let (answers, answer) = AsyncStream<Bool>.makeStream()
        let asking = Task { answer.yield(await request()) }
        let waiting = Task {
            try? await Task.sleep(for: limit)
            answer.yield(false)
        }
        defer {
            asking.cancel()
            waiting.cancel()
        }
        for await first in answers { return first }
        return false
    }

    // MARK: - Preferencia

    /// Enciende o apaga los avisos de la cuenta. Si no se puede guardar, el switch vuelve a como estaba.
    public func setNotifiesMovements(_ isOn: Bool) async {
        guard let user = session.userID, !isSavingPreference, isOn != notifiesMovements else { return }
        isSavingPreference = true
        preferenceFailed = false
        preferenceChanges += 1
        notifiesMovements = isOn
        do {
            try await devices.setNotifiesMovements(isOn, for: user)
        } catch {
            if session.userID == user {
                notifiesMovements = !isOn
                preferenceFailed = true
            }
        }
        isSavingPreference = false
    }

    private func loadPreference() async {
        // Mientras se guarda un cambio, la base todavía contesta lo de antes.
        guard let user = session.userID, !isSavingPreference else { return }
        let changes = preferenceChanges
        guard let saved = try? await devices.notifiesMovements(for: user) else { return }
        if session.userID == user, preferenceChanges == changes { notifiesMovements = saved }
    }

    // MARK: - Abrir el cruce de un aviso

    /// La persona tocó un aviso. Espera en `pendingCruceID` hasta que la sesión esté lista.
    public func tapped(cruceID: UUID) {
        pendingCruceID = cruceID
    }

    /// Ya se puede abrir `pendingCruceID`.
    public var opensPendingCruce: Bool {
        pendingCruceID != nil && session.isReady && session.phase == .main
    }

    /// Abre el inicio del cruce del aviso. Si no está entre los cargados, los recarga; si ya no existe, abre el inicio.
    public func openPendingCruce(with router: Router) async {
        guard opensPendingCruce, let id = pendingCruceID else { return }
        pendingCruceID = nil
        if !session.cruces.contains(where: { $0.id == id }) { await session.refresh() }
        guard session.phase == .main else { return }
        guard session.cruces.contains(where: { $0.id == id }) else {
            router.popToRoot()
            return
        }
        session.open(id)
        router.path = session.showsCruceList ? [.cruce(id)] : []
    }
}
