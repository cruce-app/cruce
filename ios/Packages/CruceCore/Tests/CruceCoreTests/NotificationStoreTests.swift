import Foundation
import Testing

@testable import CruceCore

/// Permiso, registro del teléfono, preferencia y abrir el cruce de un aviso (cambio notificaciones-push).
@MainActor
@Suite("Notificaciones")
struct NotificationStoreTests {
    private let joanID = UUID(uuidString: "11111111-1111-1111-1111-111111111111")!
    private let jesusID = UUID(uuidString: "22222222-2222-2222-2222-222222222222")!
    private let anaID = UUID(uuidString: "33333333-3333-3333-3333-333333333333")!
    private let token = Data([0x0a, 0xff, 0x10])

    /// Lo que comparten las pruebas: la base y el iPhone en memoria.
    private struct World {
        let accounts: InMemoryAccountDirectory
        let auth: InMemoryAuthService
        let system: InMemoryPushSystem
        let devices: InMemoryDeviceDirectory
        let session: SessionStore
        let store: NotificationStore
        let defaults: UserDefaults
    }

    private func makeWorld(
        user: UUID? = nil, linkedTo others: [UUID] = [], permission: PushPermission = .notAsked,
        answer: PushPermission = .granted, defaults: UserDefaults? = nil, devices: InMemoryDeviceDirectory? = nil
    ) async -> World {
        let accounts = InMemoryAccountDirectory(profiles: [
            Profile(id: joanID, displayName: "Joan"), Profile(id: jesusID, displayName: "Jesús"),
            Profile(id: anaID, displayName: "Ana"),
        ])
        for other in others { await accounts.link(user ?? joanID, other) }
        let auth = InMemoryAuthService(signedIn: user ?? joanID)
        let session = SessionStore(
            phase: .onboarding, me: Member(name: "Tú", avatarColor: .yellow, tikeVariant: .rosa),
            partner: Member(name: "Tu amigo", avatarColor: .violet, tikeVariant: .verde),
            auth: auth, directory: accounts, isReady: false)
        await session.refresh()
        let system = InMemoryPushSystem(permission: permission, answer: answer)
        let devices = devices ?? InMemoryDeviceDirectory()
        let defaults = defaults ?? UserDefaults(suiteName: "NotificationStoreTests-\(UUID().uuidString)")!
        let store = NotificationStore(
            session: session, system: system, devices: devices, defaults: defaults, signOutLimit: .milliseconds(50))
        return World(
            accounts: accounts, auth: auth, system: system, devices: devices, session: session, store: store,
            defaults: defaults)
    }

    // MARK: - Permiso

    @Test("Con un cruce abierto pide el permiso una vez y registra el teléfono")
    func asksOnHome() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        #expect(await world.system.requests == 1)
        #expect(await world.system.isRegistered)
        #expect(world.store.permission == .granted)
        #expect(await world.devices.devices == ["0aff10": joanID])
    }

    @Test("Sin un cruce abierto no pide el permiso")
    func doesNotAskWithoutCruce() async {
        let world = await makeWorld()
        await world.store.sync()
        #expect(world.session.phase == .invite)
        #expect(await world.system.requests == 0)
        #expect(await !world.system.isRegistered)
    }

    @Test("Con todos los cruces cerrados tampoco lo pide")
    func doesNotAskWithClosedCruces() async {
        let world = await makeWorld(linkedTo: [jesusID])
        #expect(await world.session.closeOpenCruce())
        await world.store.sync()
        #expect(await world.system.requests == 0)
    }

    @Test("Si lo niega, no vuelve a preguntar ni registra el teléfono")
    func denied() async {
        let world = await makeWorld(linkedTo: [jesusID], answer: .denied)
        await world.store.sync()
        await world.store.sync()
        #expect(world.store.permission == .denied)
        #expect(await world.system.requests == 1)
        #expect(await !world.system.isRegistered)
    }

    @Test("Si lo activa después en los Ajustes del iPhone, el teléfono se registra al volver")
    func grantedLater() async {
        let world = await makeWorld(linkedTo: [jesusID], permission: .denied)
        await world.store.sync()
        #expect(await !world.system.isRegistered)
        await world.system.set(permission: .granted)
        await world.store.sync()
        #expect(world.store.permission == .granted)
        #expect(await world.system.isRegistered)
    }

    @Test("Con el permiso ya dado, se registra en cada arranque aunque todavía no haya un cruce")
    func registersOnEveryLaunch() async {
        let world = await makeWorld(permission: .granted)
        await world.store.sync()
        #expect(await world.system.requests == 0)
        #expect(await world.system.isRegistered)
    }

    // MARK: - Preferencia

    @Test("El switch empieza encendido y trae lo guardado en la cuenta")
    func loadsPreference() async {
        let world = await makeWorld(linkedTo: [jesusID])
        #expect(world.store.notifiesMovements)
        await world.devices.save(false, for: joanID)
        await world.store.sync()
        #expect(!world.store.notifiesMovements)
    }

    @Test("Apagar el switch se guarda en la cuenta")
    func savesPreference() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.setNotifiesMovements(false)
        #expect(!world.store.notifiesMovements)
        #expect(!world.store.preferenceFailed)
        #expect(await world.devices.preferences == [joanID: false])
    }

    @Test("Sin conexión el switch vuelve a como estaba y lo dice")
    func preferenceFails() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.devices.set(offline: true)
        await world.store.setNotifiesMovements(false)
        #expect(world.store.notifiesMovements)
        #expect(world.store.preferenceFailed)
        await world.devices.set(offline: false)
        await world.store.setNotifiesMovements(false)
        #expect(!world.store.preferenceFailed)
        #expect(!world.store.notifiesMovements)
    }

    // MARK: - Cerrar sesión

    @Test("Volver a la app mientras se guarda el switch no lo devuelve a lo de antes")
    func staleReadDoesNotFlipTheSwitch() async {
        let world = await makeWorld(linkedTo: [jesusID], permission: .granted)
        let devices = SlowDeviceDirectory(delay: .milliseconds(100))
        let store = NotificationStore(
            session: world.session, system: world.system, devices: devices, defaults: world.defaults)
        let change = Task { await store.setNotifiesMovements(false) }
        while !store.isSavingPreference { await Task.yield() }
        await store.sync()
        await change.value
        #expect(!store.notifiesMovements)
        #expect(await !devices.isOn)
    }

    @Test("Cerrar sesión borra el teléfono de la base y lo apaga en iOS")
    func signOut() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        await world.store.setNotifiesMovements(false)
        await world.store.signOut { await world.session.signOut() }
        #expect(await world.devices.devices.isEmpty)
        #expect(await !world.system.isRegistered)
        #expect(world.store.notifiesMovements, "Quien entre después no hereda el switch")
    }

    @Test("Cerrar sesión sin conexión también deja de recibir avisos, sin quedarse esperando")
    func signOutOffline() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        await world.devices.set(hangs: true)
        let start = ContinuousClock.now
        await world.store.signOut { await world.session.signOut() }
        #expect(ContinuousClock.now - start < .seconds(5))
        #expect(await !world.system.isRegistered)
    }

    @Test("Cerrar sesión no espera a una base que ignora la cancelación", .timeLimit(.minutes(1)))
    func signOutWithStubbornDirectory() async {
        let world = await makeWorld(linkedTo: [jesusID], permission: .granted)
        let store = NotificationStore(
            session: world.session, system: world.system, devices: SlowDeviceDirectory(delay: .seconds(3)),
            defaults: world.defaults, signOutLimit: .milliseconds(50))
        let registration = Task { await store.received(token: token) }
        await Task.yield()
        let start = ContinuousClock.now
        await store.signOut { await world.session.signOut() }
        #expect(ContinuousClock.now - start < .seconds(2))
        #expect(world.session.userID == nil)
        #expect(await !world.system.isRegistered)
        registration.cancel()
    }

    @Test("Un token que llega después de cerrar sesión no se registra")
    func lateToken() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.signOut { await world.session.signOut() }
        await world.store.received(token: token)
        #expect(await world.devices.devices.isEmpty)
    }

    @Test("Un token que llega mientras se cierra la sesión tampoco")
    func tokenWhileStopping() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.signOut {
            await world.store.received(token: token)
            await world.store.sync()
            await world.session.signOut()
        }
        #expect(await !world.system.isRegistered)
        #expect(await world.devices.devices.isEmpty)
    }

    @Test("Ana entra en el teléfono de Joan: el teléfono pasa a ser de Ana")
    func anotherAccount() async {
        let joan = await makeWorld(linkedTo: [jesusID])
        await joan.store.sync()
        await joan.store.received(token: token)
        let ana = await makeWorld(
            user: anaID, linkedTo: [jesusID], permission: .granted, defaults: joan.defaults, devices: joan.devices)
        await ana.store.sync()
        await ana.store.received(token: token)
        #expect(await ana.devices.devices == ["0aff10": anaID])
    }

    @Test("Si el teléfono seguía a nombre de Joan y no se puede pasar a Ana, iOS deja de recibir avisos")
    func anotherAccountOffline() async {
        let joan = await makeWorld(linkedTo: [jesusID])
        await joan.store.sync()
        await joan.store.received(token: token)
        await joan.devices.set(offline: true)
        await joan.store.signOut { await joan.session.signOut() }
        #expect(await joan.devices.devices == ["0aff10": joanID])

        let ana = await makeWorld(
            user: anaID, linkedTo: [jesusID], permission: .granted, defaults: joan.defaults, devices: joan.devices)
        await ana.store.sync()
        #expect(await ana.system.isRegistered)
        await ana.store.received(token: token)
        #expect(await !ana.system.isRegistered)
    }

    @Test("Si falla el registro de quien ya lo tenía, sigue recibiendo avisos")
    func ownRegistrationFails() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        await world.devices.set(offline: true)
        await world.store.sync()
        await world.store.received(token: token)
        #expect(await world.system.isRegistered)
    }

    @Test("Si la sesión se perdió sin cerrarla, el teléfono deja de recibir avisos")
    func lostSession() async throws {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        try await world.auth.signOut()
        await world.session.refresh()
        await world.store.sync()
        #expect(world.session.userID == nil)
        #expect(await !world.system.isRegistered)
    }

    @Test("Borrar la cuenta apaga los avisos en este iPhone")
    func accountDeleted() async {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        #expect(await world.session.deleteAccount())
        await world.store.accountDeleted()
        #expect(await !world.system.isRegistered)
    }

    @Test("Volver a entrar después de cerrar sesión registra el teléfono otra vez")
    func signInAgain() async throws {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.store.sync()
        await world.store.received(token: token)
        await world.store.signOut { await world.session.signOut() }
        await world.session.sendCode(to: "joan@example.com")
        await world.session.verify(code: "123456")
        await world.store.sync()
        await world.store.received(token: token)
        #expect(world.session.userID != nil)
        #expect(await world.devices.devices.count == 1)
    }

    // MARK: - Abrir el cruce

    @Test("Con un solo cruce, tocar el aviso vuelve al inicio")
    func opensOnlyCruce() async {
        let world = await makeWorld(linkedTo: [jesusID])
        let router = Router(path: [.settings])
        world.store.tapped(cruceID: world.session.cruces[0].id)
        await world.store.openPendingCruce(with: router)
        #expect(router.path.isEmpty)
        #expect(world.session.openCruceID == world.session.cruces[0].id)
        #expect(world.store.pendingCruceID == nil)
    }

    @Test("Con dos cruces, abre el del aviso")
    func opensTheRightCruce() async throws {
        let world = await makeWorld(linkedTo: [jesusID, anaID])
        let ana = try #require(world.session.cruces.first { $0.partner.id == anaID })
        let router = Router(path: [.settings, .profile])
        world.store.tapped(cruceID: ana.id)
        await world.store.openPendingCruce(with: router)
        #expect(router.path == [.cruce(ana.id)])
    }

    @Test("Un aviso tocado antes de tener la sesión espera")
    func waitsForSession() async {
        let world = await makeWorld(linkedTo: [jesusID])
        let cruce = world.session.cruces[0].id
        await world.session.signOut()
        let router = Router()
        world.store.tapped(cruceID: cruce)
        await world.store.openPendingCruce(with: router)
        #expect(world.store.pendingCruceID == cruce)
    }

    @Test("Un cruce que todavía no se había cargado se busca antes de abrirlo")
    func findsNewCruce() async throws {
        let world = await makeWorld(linkedTo: [jesusID])
        await world.accounts.link(joanID, anaID)
        let links = try await world.accounts.cruces(for: joanID)
        let ana = try #require(links.first { $0.partner.id == anaID })
        let router = Router()
        world.store.tapped(cruceID: ana.id)
        await world.store.openPendingCruce(with: router)
        #expect(router.path == [.cruce(ana.id)])
    }

    @Test("Un cruce que ya no está abre el inicio")
    func unknownCruce() async {
        let world = await makeWorld(linkedTo: [jesusID])
        let router = Router(path: [.settings])
        world.store.tapped(cruceID: UUID())
        await world.store.openPendingCruce(with: router)
        #expect(router.path.isEmpty)
        #expect(world.store.pendingCruceID == nil)
    }

    @Test("Del aviso solo se lee el cruce, y si no viene no pasa nada")
    func readsPayload() {
        let id = UUID()
        #expect(PushPayload.cruceID(from: ["ledger_id": id.uuidString.lowercased(), "aps": [:]]) == id)
        #expect(PushPayload.cruceID(from: ["ledger_id": "otra cosa"]) == nil)
        #expect(PushPayload.cruceID(from: ["ledger_id": 7]) == nil)
        #expect(PushPayload.cruceID(from: [:]) == nil)
    }
}

/// Una base lenta que ignora la cancelación. Las lecturas contestan enseguida lo que haya guardado.
private actor SlowDeviceDirectory: DeviceDirectory {
    private(set) var isOn = true
    private let delay: Duration

    init(delay: Duration) { self.delay = delay }

    func register(token: String, for userID: UUID) async throws { await wait() }
    func unregister(token: String, for userID: UUID) async throws { await wait() }
    func notifiesMovements(for userID: UUID) async throws -> Bool { isOn }
    func setNotifiesMovements(_ isOn: Bool, for userID: UUID) async throws {
        await wait()
        self.isOn = isOn
    }

    private func wait() async {
        let delay = delay
        await Task.detached { try? await Task.sleep(for: delay) }.value
    }
}
